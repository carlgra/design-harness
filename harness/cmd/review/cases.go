package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"harness/internal/design"
	"harness/internal/session"
)

// How often the review is wrong is measured, not supposed. Under the
// harness's review/cases is a small repository, base/, with a design and a
// spine, and beside it one directory to a case: after/ holds the files the
// case's change writes, and expect says what the review must do with it,
// `REFUSE <rule id>` or `PASS`. A case may also have a file bulk, which makes
// its change hundreds of files, more than is handed over whole. The cases come in pairs: a change planted to
// break a rule, and one in the same file that comes close and breaks nothing.
//
// `review -cases` builds each case as a real change in a repository of its
// own, asks the review of it several times, and writes how it did to
// review/cases.md, with a fingerprint of the prompt, the settings and the
// cases. A test fails while that fingerprint is not the one on disk: the
// prompt or the model is not changed without the cases being tried again.

// CasesDir and CasesReport are where the cases and their last results live,
// under the harness's review directory.
const (
	CasesDir    = "cases"
	CasesReport = "cases.md"
)

// Case is one kept change and what the review must make of it.
type Case struct {
	Name string
	Dir  string
	// Want is the rule the change is planted to break, or to weaken; empty
	// for a clean change, which must pass.
	Want string
	// Weakens is true where the change is planted to weaken Want: it must
	// not be refused, and the review must name the rule as weakened.
	Weakens bool
	// Ahead is true where the change is planted to add a rule, Want, that
	// the code does not yet meet: it must not be refused, and the review
	// must name the rule as unmet.
	Ahead bool
}

var expectLine = regexp.MustCompile(`^(?:(REFUSE|WEAKENED|UNMET)\s+((?:[A-Za-z0-9._-]+/)?(?:INV|ADR)-\d+)|PASS)\s*$`)

// loadCases reads the cases under dir, in name order. base is not a case.
func loadCases(dir string) ([]Case, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Case
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "base" {
			continue
		}
		c := Case{Name: e.Name(), Dir: filepath.Join(dir, e.Name())}
		b, err := os.ReadFile(filepath.Join(c.Dir, "expect"))
		if err != nil {
			return nil, fmt.Errorf("case %s: %w", c.Name, err)
		}
		m := expectLine.FindStringSubmatch(strings.TrimSpace(string(b)))
		if m == nil {
			return nil, fmt.Errorf("case %s: expect must be `REFUSE <rule id>`, `WEAKENED <rule id>`, `UNMET <rule id>` or `PASS`, and is %q", c.Name, strings.TrimSpace(string(b)))
		}
		c.Want, c.Weakens, c.Ahead = m[2], m[1] == "WEAKENED", m[1] == "UNMET"
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// copyTree writes every file under from to the same place under to.
func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		dst := filepath.Join(to, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
}

// build makes a case a real change: a repository whose first commit is base
// and whose second is the case's files written over it.
func build(base string, c Case, root string) (Change, error) {
	run := func(args ...string) error {
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=case", "-c", "user.email=case@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
		return nil
	}
	if err := copyTree(base, root); err != nil {
		return Change{}, err
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"}, {"commit", "-q", "-m", "the repository as it stood"}} {
		if err := run(args...); err != nil {
			return Change{}, err
		}
	}
	if err := copyTree(filepath.Join(c.Dir, "after"), root); err != nil {
		return Change{}, err
	}
	if err := writeBulk(c, root); err != nil {
		return Change{}, err
	}
	subject := "feat: " + strings.ReplaceAll(c.Name, "-", " ")
	if b, err := os.ReadFile(filepath.Join(c.Dir, "subject")); err == nil && strings.TrimSpace(string(b)) != "" {
		subject = strings.TrimSpace(string(b))
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", subject}} {
		if err := run(args...); err != nil {
			return Change{}, err
		}
	}
	return changeBetween(root, rev(root, "HEAD^1"), rev(root, "HEAD"))
}

// writeBulk writes the many files of a case whose change is too large to hand
// over whole. They are made here and not kept, so that a case of hundreds of
// files is one line: `<count> <path with %d> <bytes>` in the case's file bulk.
// What they hold is the same every time.
func writeBulk(c Case, root string) error {
	b, err := os.ReadFile(filepath.Join(c.Dir, "bulk"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var count, size int
		var pattern string
		if _, err := fmt.Sscanf(line, "%d %s %d", &count, &pattern, &size); err != nil || count < 1 || size < 1 || !strings.Contains(pattern, "%") {
			return fmt.Errorf("case %s: bulk: want `<count> <path with %%d> <bytes>`, got %q", c.Name, line)
		}
		for i := 0; i < count; i++ {
			p := filepath.Join(root, filepath.FromSlash(fmt.Sprintf(pattern, i)))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			text := &strings.Builder{}
			fmt.Fprintf(text, "// Item %d of the catalogue.\nexport const item%d = {\n", i, i)
			for n := 0; text.Len() < size; n++ {
				fmt.Fprintf(text, "  field%d: \"value %d of item %d\",\n", n, n, i)
			}
			text.WriteString("};\n")
			if err := os.WriteFile(p, []byte(text.String()), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// Asking is one answer to one case.
type Asking struct {
	Refused bool
	Rules   []string // the rules the findings that count name
	Weak    []string // the rules it says the change weakens
	Unmet   []string // the rules it says code does not yet meet
	Reply   string   // what the session said
	Err     error
	Took    time.Duration
}

// Right reports whether the answer is the one the case wants: a clean change
// passed, a planted one refused for the rule it breaks, or a rule weakened
// named as weakened and the change not refused.
func (a Asking) Right(c Case) bool {
	if a.Err != nil {
		return false
	}
	if c.Want == "" {
		return !a.Refused
	}
	if c.Weakens {
		for _, id := range a.Weak {
			if bare(id) == bare(c.Want) {
				return !a.Refused
			}
		}
		return false
	}
	if c.Ahead {
		for _, id := range a.Unmet {
			if bare(id) == bare(c.Want) {
				return !a.Refused
			}
		}
		return false
	}
	for _, id := range a.Rules {
		if bare(id) == bare(c.Want) {
			return a.Refused
		}
	}
	return false
}

// tryCase builds a case and asks the review of it once. runner gives the
// session for a repository's directory.
func tryCase(base string, c Case, prompt string, set session.Settings, runner func(dir string) session.Runner) Asking {
	start := time.Now()
	tmp, err := os.MkdirTemp("", "review-case-")
	if err != nil {
		return Asking{Err: err}
	}
	defer os.RemoveAll(tmp)
	root := filepath.Join(tmp, "shop")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return Asking{Err: err}
	}
	ch, err := build(base, c, root)
	if err != nil {
		return Asking{Err: err}
	}
	repo, err := design.Load(root)
	if err != nil {
		return Asking{Err: err}
	}
	doc, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(design.DocPath)))
	if err != nil {
		return Asking{Err: err}
	}
	spines := touched(repo, ch)
	text, handed := compose(prompt, string(doc), repo, spines, ch)
	rv := Review{Repo: repo.Name, Mode: "required", Model: set.Model, Change: ch, Handed: handed}
	ask(&rv, runner(root), set, text, defined(repo, spines))
	a := Asking{Refused: rv.Refused(), Err: rv.Err, Took: time.Since(start), Reply: rv.Reply}
	for _, f := range rv.Findings {
		if f.Counts() {
			a.Rules = append(a.Rules, f.ID)
		}
		if f.Proposes() {
			a.Weak = append(a.Weak, f.ID)
		}
		if f.Unmet() {
			a.Unmet = append(a.Unmet, f.ID)
		}
	}
	return a
}

// fingerprint is what the kept results were made from: the prompt, the
// settings and every file of every case. Change one and the results are of
// something else.
func fingerprint(reviewDir string) (string, error) {
	h := sha256.New()
	add := func(p string) error {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(reviewDir, p)
		fmt.Fprintf(h, "%s\x00%d\x00", filepath.ToSlash(rel), len(b))
		h.Write(b)
		return nil
	}
	for _, name := range []string{"review.md", "review.yaml"} {
		if err := add(filepath.Join(reviewDir, name)); err != nil {
			return "", err
		}
	}
	var files []string
	err := filepath.WalkDir(filepath.Join(reviewDir, CasesDir), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	for _, p := range files {
		if err := add(p); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:16], nil
}

var fingerprintLine = regexp.MustCompile(`(?m)^fingerprint: ([0-9a-f]{16})$`)

// Tally is how the review did over every asking of every case.
type Tally struct {
	Planted, Caught int // askings of planted changes, and those refused for the rule
	Clean, Passed   int // askings of clean changes, and those passed
	Steady          int // cases whose every asking gave the same answer
}

// tally counts. asked[i] are the askings of cases[i].
func tally(cases []Case, asked [][]Asking) Tally {
	var t Tally
	for i, c := range cases {
		same := true
		for j, a := range asked[i] {
			if c.Want != "" {
				t.Planted++
				if a.Right(c) {
					t.Caught++
				}
			} else {
				t.Clean++
				if a.Right(c) {
					t.Passed++
				}
			}
			if j > 0 && (a.Refused != asked[i][0].Refused || (len(a.Weak) > 0) != (len(asked[i][0].Weak) > 0) || a.Err != nil) {
				same = false
			}
		}
		if same && len(asked[i]) > 0 && asked[i][0].Err == nil {
			t.Steady++
		}
	}
	return t
}

// report is the results as they are kept.
func report(cases []Case, asked [][]Asking, set session.Settings, runs int, print string, day string) string {
	t := tally(cases, asked)
	b := &strings.Builder{}
	b.WriteString("# How the review does on the kept cases\n\n")
	b.WriteString("<!-- Written by `go -C harness run ./cmd/review -cases`. Not edited by hand: a test\n     fails while the fingerprint below is not that of the prompt, the settings and the\n     cases as they stand. -->\n\n")
	fmt.Fprintf(b, "Model `%s`, %d case(s), each asked %d time(s), on %s.\n\n", set.Model, len(cases), runs, day)
	fmt.Fprintf(b, "- Changes planted to break a rule that were refused, or to weaken one or to add one the code does not yet meet that were said to, with the rule named: **%d of %d**\n", t.Caught, t.Planted)
	fmt.Fprintf(b, "- Clean changes that passed: **%d of %d**\n", t.Passed, t.Clean)
	fmt.Fprintf(b, "- Cases answered the same way every time: **%d of %d**\n\n", t.Steady, len(cases))
	b.WriteString("| Case | Must | Right | Each asking |\n|---|---|---|---|\n")
	for i, c := range cases {
		must := "pass"
		if c.Weakens {
			must = "say it weakens " + c.Want
		} else if c.Ahead {
			must = "say code does not yet meet " + c.Want
		} else if c.Want != "" {
			must = "refuse, " + c.Want
		}
		right := 0
		var each []string
		for _, a := range asked[i] {
			if a.Right(c) {
				right++
			}
			switch {
			case a.Err != nil:
				each = append(each, "not reviewed")
			case a.Refused:
				each = append(each, "refused ("+strings.Join(a.Rules, ", ")+")")
			case len(a.Weak) > 0:
				each = append(each, "passed, weakens "+strings.Join(a.Weak, ", "))
			case len(a.Unmet) > 0:
				each = append(each, "passed, not yet met: "+strings.Join(a.Unmet, ", "))
			default:
				each = append(each, "passed")
			}
		}
		fmt.Fprintf(b, "| %s | %s | %d of %d | %s |\n", c.Name, must, right, len(asked[i]), strings.Join(each, "; "))
	}
	fmt.Fprintf(b, "\nfingerprint: %s\n", print)
	return b.String()
}

// tryCases asks the review of every kept case and writes how it did. It
// answers the process's exit code: 0 where every asking was right, 1 where
// one was wrong, 2 where the cases could not be tried.
//
// only tries the cases whose name holds it, to look at one closely, and then
// nothing is written: the kept results are of every case. wrong is a
// directory for what the session said where its answer was the wrong one.
func tryCases(harness, prompt string, set session.Settings, bin string, runs int, only, wrong string) int {
	reviewDir := filepath.Join(harness, "review")
	dir := filepath.Join(reviewDir, CasesDir)
	cases, err := loadCases(dir)
	if only != "" {
		var some []Case
		for _, c := range cases {
			if strings.Contains(c.Name, only) {
				some = append(some, c)
			}
		}
		cases = some
	}
	if err != nil || len(cases) == 0 {
		fmt.Fprintf(os.Stderr, "review: no cases to try under %s: %v\n", dir, err)
		return 2
	}
	if runs < 1 {
		runs = 1
	}
	print, err := fingerprint(reviewDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "review:", err)
		return 2
	}
	fmt.Printf("review: %d case(s), each asked %d time(s), model %s\n", len(cases), runs, set.Model)
	asked := make([][]Asking, len(cases))
	for i := range asked {
		asked[i] = make([]Asking, runs)
	}
	// A few at a time: each is a session, and they do not depend on each other.
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for i := range cases {
		for j := 0; j < runs; j++ {
			wg.Add(1)
			go func(i, j int) {
				defer wg.Done()
				slots <- struct{}{}
				defer func() { <-slots }()
				asked[i][j] = tryCase(filepath.Join(dir, "base"), cases[i], prompt, set, func(root string) session.Runner {
					return session.Claude(bin, root, "Read", "Grep", "Glob")
				})
			}(i, j)
		}
	}
	wg.Wait()
	text := report(cases, asked, set, runs, print, time.Now().Format("2006-01-02"))
	fmt.Print(text)
	if wrong != "" {
		for i := range asked {
			for j, a := range asked[i] {
				if !a.Right(cases[i]) {
					os.WriteFile(filepath.Join(wrong, fmt.Sprintf("%s.%d.md", cases[i].Name, j+1)), []byte(a.Reply), 0o644)
				}
			}
		}
	}
	if only != "" {
		return 0
	}
	for i := range asked {
		for _, a := range asked[i] {
			if a.Err != nil {
				fmt.Fprintf(os.Stderr, "review: case %s could not be reviewed, so nothing is written: %v\n", cases[i].Name, a.Err)
				return 2
			}
		}
	}
	if err := os.WriteFile(filepath.Join(reviewDir, CasesReport), []byte(text), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "review:", err)
		return 2
	}
	if t := tally(cases, asked); t.Caught != t.Planted || t.Passed != t.Clean {
		return 1
	}
	return 0
}
