// Command coldread asks two sessions with no memory whether a design is
// ready, each handed design/DESIGN.md and one question. Comprehension: say
// what the repository is for and how it works. Readiness: for the change at
// hand, say whether the design is enough to implement it in one pass.
//
// At a push, `-changed <base>` puts the comprehension question to a session
// for each design document the change alters, and a document it cannot
// explain refuses the push (changed.go). Asked by hand it is advice. Each
// session is the claude command-line tool in print mode with no tools and no
// persisted session, so that it has the design and nothing else. The model,
// and the verdict line are in harness/coldread/coldread.yaml; the
// two prompts are beside it.
//
//	go -C harness run ./cmd/coldread -change "what the pull request does"
//	go -C harness run ./cmd/coldread -change-file note.md -out coldread.md
//	go -C harness run ./cmd/coldread -only comprehension
//	go -C harness run ./cmd/coldread -spine checkout -change "..."   # one area: the design and its spine
//
// It prints each verdict with the session's reasons and writes them as
// markdown to -out, for the pull request.
//
// A document that is not a design, a skeleton nobody has drafted, one that
// accounts for no files or one without the sections that hold what governs,
// is refused before any session is started, with what to do first.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"harness/internal/design"
	"harness/internal/session"
)

// testNames are the two, in the order they are run and reported. Each has a
// prompt file of the same name beside the settings.
var testNames = []string{"comprehension", "readiness"}

type test struct {
	Name   string
	Prompt string
}

type verdict struct {
	Test  string
	Model string
	Pass  bool
	Reply string
	Err   error
}

func main() {
	rootFlag := flag.String("root", "", "repository root (default: walk up from the working directory)")
	changeFlag := flag.String("change", "", "what the pull request does, for the readiness test")
	changeFile := flag.String("change-file", "", "read the change from this file instead, a design note for instance")
	outFlag := flag.String("out", "", "write the verdicts as markdown to this path, for the pull request")
	claudeBin := "claude"
	if b := os.Getenv("HARNESS_CLAUDE"); b != "" {
		claudeBin = b
	}
	claudeFlag := flag.String("claude", claudeBin, "the claude command-line tool (default: $HARNESS_CLAUDE, or claude)")
	onlyFlag := flag.String("only", "", "run one test only: comprehension or readiness")
	spineFlag := flag.String("spine", "", "ask about one area: the session is handed the design and that area's spine")
	harnessFlag := flag.String("harness", "", "the harness directory (default: found from the repository)")
	changedFlag := flag.String("changed", "", "read each design document changed since this commit, and answer 1 where one fails: what the push runs")
	casesFlag := flag.Bool("cases", false, "try the cold read on the kept cases under coldread/cases, and write how it did to coldread/cases.md")
	runsFlag := flag.Int("runs", 3, "with -cases: how many times each case is asked")
	wrongFlag := flag.String("wrong", "", "with -cases: a directory to write each wrong answer's reply to")
	flag.Parse()
	design.ForgetGitEnv()

	root, err := design.FindRoot(*rootFlag)
	if err != nil {
		fatal(err)
	}
	repo, err := design.Load(root)
	if err != nil {
		fatal(err)
	}
	main, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(design.DocPath)))
	if err != nil {
		fatal(err)
	}
	harness := *harnessFlag
	if harness == "" {
		if harness, err = design.FindHarness(root); err != nil {
			fatal(err)
		}
	}
	if *casesFlag {
		tryCases(harness, *runsFlag, *claudeFlag, *wrongFlag)
		return
	}
	if *changedFlag != "" {
		changed(root, repo, string(main), harness, *changedFlag, *outFlag, *claudeFlag)
		return
	}
	head, reading, err := handed(repo, string(main), *spineFlag)
	if err != nil {
		fatal(err)
	}
	// A DOCUMENT THAT IS NOT A DESIGN IS REFUSED HERE, before a session is
	// started or anything else is asked for. A session handed one says so
	// only in its verdict, as an ordinary FAIL, after it has been paid for.
	if why, first := notADesign(repo, string(main), *spineFlag, design.Rel(root, harness)); why != "" {
		fmt.Fprintf(os.Stderr, "coldread: no design to test, and no session was started: %s.\n", why)
		fmt.Fprintf(os.Stderr, "coldread: first, %s. Then ask again.\n", first)
		os.Exit(2)
	}

	s, err := loadSettings(harness)
	if err != nil {
		fatal(err)
	}
	tests, err := loadTests(harness, *onlyFlag)
	if err != nil {
		fatal(err)
	}

	change := *changeFlag
	if *changeFile != "" {
		p, _ := design.Abs(*changeFile)
		b, err := os.ReadFile(p)
		if err != nil {
			fatal(err)
		}
		change = string(b)
	}
	if asksReadiness(tests) && strings.TrimSpace(change) == "" {
		fatal(errors.New("the readiness test needs the change: -change \"...\" or -change-file <path>; or ask comprehension alone with -only comprehension"))
	}

	fmt.Printf("coldread: %s: %d session(s) with no memory, model %s, reading %s\n", repo.Name, len(tests), s.Model, strings.Join(reading, " and "))
	verdicts := run(tests, head, change, s, session.Claude(*claudeFlag, os.TempDir()))
	failed := false
	for _, v := range verdicts {
		fmt.Println()
		fmt.Println(headline(v))
		fmt.Println(indent(reasons(v)))
		if !v.Pass {
			failed = true
		}
	}
	if *outFlag != "" {
		p, _ := design.Abs(*outFlag)
		if err := os.WriteFile(p, []byte(markdown(repo.Name, reading, verdicts)), 0o644); err != nil {
			fatal(err)
		}
	}
	fmt.Println()
	if failed {
		fmt.Println("coldread: a session with no memory could not explain or build from this design; the reasons are above. Read them before merging.")
		os.Exit(1)
	}
	fmt.Println("coldread: ready. Every session passed.")
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "coldread:", err)
	os.Exit(2)
}

func asksReadiness(tests []test) bool {
	for _, t := range tests {
		if t.Name == "readiness" {
			return true
		}
	}
	return false
}

// loadSettings reads the settings beside the prompts.
func loadSettings(harness string) (session.Settings, error) {
	p := filepath.Join(harness, "coldread", "coldread.yaml")
	s, err := session.Load(p)
	if err != nil {
		return s, err
	}
	if strings.TrimSpace(s.Verdict) == "" {
		return s, fmt.Errorf("%s: verdict is empty", p)
	}
	return s, nil
}

// loadTests reads the two prompts, or the one asked for.
func loadTests(harness, only string) ([]test, error) {
	var tests []test
	for _, name := range testNames {
		if only != "" && only != name {
			continue
		}
		b, err := os.ReadFile(filepath.Join(harness, "coldread", name+".md"))
		if err != nil {
			return nil, err
		}
		tests = append(tests, test{Name: name, Prompt: string(b)})
	}
	if len(tests) == 0 {
		return nil, fmt.Errorf("-only %q is not one of %s", only, strings.Join(testNames, ", "))
	}
	return tests, nil
}

// governing are the sections a document must have to be a design: where its
// invariants are, where its decisions are, and which files realise them.
var governing = []string{"What must always hold", "Decisions", "Files"}

// notADesign says why there is no design here to put to a session, and what
// to do first, or "" when there is one. It looks at the document and judges
// nothing in it: a skeleton nobody has drafted, known by the line it
// carries; frontmatter that accounts for no file; or a document without the
// sections that hold what governs. A design with marks still in it is a
// design, and a cold read is how a draft is tried. harness is the way to
// the harness from the repository, for the commands it names.
func notADesign(repo *design.Repo, main, spine, harness string) (why, first string) {
	draft := "go -C " + harness + " run ./cmd/reverse draft"
	switch {
	case design.IsSkeleton(main):
		return design.DocPath + " is still a skeleton, with every section a question",
			"draft it with  " + draft + "  and answer each " + design.Unfinished + " it leaves"
	case len(repo.Design.Files) == 0 && len(repo.Design.Spines) == 0:
		return design.DocPath + " accounts for no files: files: in its frontmatter is empty, so it is the design of no code",
			"list the code it governs under files:, or move it aside and start from a skeleton with  go -C " + harness + " run ./cmd/reverse skeleton  and then  " + draft
	}
	if missing := missingSections(main, governing); len(missing) > 0 {
		return fmt.Sprintf("%s has no section %s, so it does not say what governs the code", design.DocPath, strings.Join(missing, ", ")),
			"write them, to the shape in " + harness + "/templates/DESIGN.md; over a skeleton,  " + draft + "  writes a first version"
	}
	if spine != "" {
		if sp := repo.Spine(spine); sp != nil && design.IsSkeleton(sp.Doc) {
			return sp.Path + " is still a skeleton, with every section a question",
				"draft it with  " + draft + " -spine " + spine + "  and answer each " + design.Unfinished + " it leaves"
		}
	}
	return "", ""
}

// missingSections are the names among want that no heading of the document
// opens with, case and a leading "The" aside, as a note's sections are
// matched. A heading inside a code fence is an example and not a section.
func missingSections(doc string, want []string) []string {
	var titles []string
	fenced := false
	for _, line := range strings.Split(doc, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") {
			fenced = !fenced
			continue
		}
		if fenced || !strings.HasPrefix(t, "#") {
			continue
		}
		title := strings.ToLower(strings.TrimSpace(strings.TrimLeft(t, "#")))
		titles = append(titles, strings.TrimPrefix(title, "the "))
	}
	var missing []string
	for _, w := range want {
		found := false
		for _, title := range titles {
			if strings.HasPrefix(title, strings.ToLower(w)) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, `"`+w+`"`)
		}
	}
	return missing
}

// handed is the document a session is given, and the files it is made of:
// the design alone, or, for one area, the design and then that area's spine.
// No other spine is ever handed over: an area's rules are read with the
// design and without the other areas', by a session as by a person.
func handed(repo *design.Repo, main, spine string) (string, []string, error) {
	if spine == "" {
		return main, []string{design.DocPath}, nil
	}
	sp := repo.Spine(spine)
	if sp == nil {
		return "", nil, fmt.Errorf("the design defines no area called %s (%s spines:)", spine, design.DocPath)
	}
	if sp.Err != nil {
		return "", nil, fmt.Errorf("%s: %v", sp.Path, sp.Err)
	}
	b := &strings.Builder{}
	b.WriteString(strings.TrimSpace(main))
	fmt.Fprintf(b, "\n\n---\n\nThe document above is the design of the whole repository. Below is the spine of one area of it, `%s`, at `%s`: the rules of that area alone, under the files the design gives it. What is asked about the repository is asked about this area, within the repository. The spines of the other areas are withheld on purpose, as they are from whoever changes this one: that their insides are not described here is not a gap.\n\n", sp.Name, sp.Path)
	b.WriteString(strings.TrimSpace(sp.Doc))
	b.WriteString("\n")
	return b.String(), []string{design.DocPath, sp.Path}, nil
}

// compose is the whole of what a session is given: its prompt, the design,
// and for the readiness test the change. Nothing else is ever added here; the
// test pins that.
func compose(t test, head, change string) string {
	b := &strings.Builder{}
	b.WriteString(strings.TrimRight(t.Prompt, "\n"))
	b.WriteString("\n\n")
	b.WriteString(strings.TrimSpace(head))
	b.WriteString("\n")
	if t.Name == "readiness" {
		b.WriteString("\n---\n\n")
		b.WriteString(strings.TrimSpace(change))
		b.WriteString("\n")
	}
	return b.String()
}

// run asks each test of its own fresh session and reads the verdicts.
func run(tests []test, head, change string, s session.Settings, r session.Runner) []verdict {
	var out []verdict
	for _, t := range tests {
		v := verdict{Test: t.Name, Model: s.Model}
		reply, err := r(s.Model, compose(t, head, change))
		v.Reply = reply
		if err != nil {
			v.Err = err
		} else if pass, found := parseVerdict(reply, s.Verdict); !found {
			v.Err = fmt.Errorf("the reply ends with no %q line; nothing else counts as a verdict", s.Verdict)
		} else {
			v.Pass = pass
		}
		out = append(out, v)
	}
	return out
}

// parseVerdict reads the verdict from the last non-empty line of a reply.
// It answers (pass, found): found is false when that line does not start
// with the prefix or says neither PASS nor FAIL. The script judges nothing;
// a reply that does not end in the form is not a pass.
func parseVerdict(reply, prefix string) (pass, found bool) {
	lines := strings.Split(strings.TrimSpace(reply), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if !strings.HasPrefix(last, prefix) {
		return false, false
	}
	switch strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(last, prefix))) {
	case "PASS":
		return true, true
	case "FAIL":
		return false, true
	}
	return false, false
}

func headline(v verdict) string {
	switch {
	case v.Err != nil:
		return fmt.Sprintf("%s: FAIL (%v)", v.Test, v.Err)
	case v.Pass:
		return v.Test + ": PASS"
	}
	return v.Test + ": FAIL"
}

func reasons(v verdict) string {
	r := strings.TrimSpace(v.Reply)
	if r == "" {
		return "(no reply)"
	}
	return r
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}

// markdown is what goes on the pull request: each verdict with its reasons.
func markdown(repo string, reading []string, verdicts []verdict) string {
	b := &strings.Builder{}
	fmt.Fprintf(b, "## Cold read: %s\n\n", repo)
	fmt.Fprintf(b, "Sessions with no memory, each handed `%s` and one question, asked by hand.\n\n", strings.Join(reading, "` and `"))
	for _, v := range verdicts {
		fmt.Fprintf(b, "<details>\n<summary><b>%s</b> · model %s</summary>\n\n%s\n\n</details>\n\n", headline(v), v.Model, reasons(v))
	}
	return b.String()
}
