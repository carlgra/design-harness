// Command review reads one change's code against the design, and refuses a
// change that breaks a rule the design states.
//
// The checker proves what a pattern, a path or a command can prove. Most of
// what a design decides is not that kind of rule: which part owns which data,
// what may call what, what must happen before what. Those were held by a
// person reading at review, which in practice is by nobody. This command is
// that reader, on every change.
//
// One session is handed the design, the spine of each area the change
// touches and no other, and the change: its commits, its design note, the
// files and the diff. It may read the repository and write nothing. It
// answers with findings in a fixed form, each naming the rule by id and the
// file and line. The command, not the session, decides the verdict: a
// finding counts only if its id is one the design or a handed spine defines
// and its file is one the change touches, and a finding the change's note
// lists under Overruled, with a reason, is said and does not refuse.
//
//	go -C harness run ./cmd/review                 # this branch against where it left the default branch
//	go -C harness run ./cmd/review -commit a1b2c3  # one past change against its first parent
//	go -C harness run ./cmd/review -out review.md  # also as Markdown, for the pull request
//
// It exits 0 where the change breaks nothing or the design says
// `review: advice`, 1 where it is refused, and 2 where no review could be
// made, which is never a pass.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"harness/internal/design"
	"harness/internal/session"
)

// maxDiff is how much of a diff is handed over whole. Past it the remaining
// files are named and the session reads them itself: a prompt that does not
// fit reviews nothing.
const maxDiff = 400_000

// Finding is one line of a session's findings.
type Finding struct {
	Kind string // BREACH, UNSTATED or UNSURE
	ID   string // the rule, where the kind names one
	Path string
	Line string
	Why  string
	// Unanchored is why a breach does not count: its rule is not one the
	// session was handed, or its file is not one the change touches.
	Unanchored string
	// Overruled is the reason the change's note gives for letting it stand.
	Overruled string
}

// Counts reports whether a finding refuses the change.
func (f Finding) Counts() bool {
	return f.Kind == "BREACH" && f.Unanchored == "" && f.Overruled == ""
}

// Change is what is reviewed.
type Change struct {
	Base, Head string
	Subjects   []string
	Paths      []string // every path it touches
	Code       []string // those the design accounts for: not the design's own documents
	Notes      map[string]string
	Diff       string
	Withheld   []string // files whose diff did not fit
}

// Review is a change reviewed.
type Review struct {
	Repo     string
	Mode     string // required or advice
	Model    string
	Change   Change
	Handed   []string // the documents the session was given
	Findings []Finding
	Reply    string
	Err      error
}

// Refused reports whether the change breaks a rule.
func (r Review) Refused() bool {
	for _, f := range r.Findings {
		if f.Counts() {
			return true
		}
	}
	return false
}

func main() {
	rootFlag := flag.String("root", "", "repository root (default: walk up from the working directory)")
	harnessFlag := flag.String("harness", "", "the harness whose review/ holds the prompt (default: the one this repository uses)")
	baseFlag := flag.String("base", "", "review HEAD against this commit (default: where the branch left the default branch)")
	commitFlag := flag.String("commit", "", "review this one past commit against its first parent, read in a checkout of its own")
	outFlag := flag.String("out", "", "also write the review as Markdown to this file")
	claudeBin := "claude"
	if b := os.Getenv("HARNESS_CLAUDE"); b != "" {
		claudeBin = b
	}
	claudeFlag := flag.String("claude", claudeBin, "the claude command-line tool (default: $HARNESS_CLAUDE, or claude)")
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
	harness := *harnessFlag
	if harness == "" {
		if harness, err = design.FindHarness(root); err != nil {
			fatal(err)
		}
	}
	mode := repo.Design.Reviewed()
	if mode == "off" {
		fmt.Println("review: the design says review: off. No session is run.")
		return
	}
	docBytes, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(design.DocPath)))
	if err != nil {
		fatal(err)
	}
	doc := string(docBytes)
	if design.IsSkeleton(doc) {
		fmt.Println("review: design/DESIGN.md is still a skeleton: there are no rules to review a change against yet.")
		return
	}
	set, err := session.Load(filepath.Join(harness, "review", "review.yaml"))
	if err != nil {
		fatal(err)
	}
	prompt, err := os.ReadFile(filepath.Join(harness, "review", "review.md"))
	if err != nil {
		fatal(err)
	}

	dir := root
	var ch Change
	if *commitFlag != "" {
		head := rev(root, *commitFlag)
		base := rev(root, *commitFlag+"^1")
		if head == "" || base == "" {
			fatal(fmt.Errorf("%s: no such commit, or it has no parent here", *commitFlag))
		}
		tree, err := os.MkdirTemp("", "review-")
		if err != nil {
			fatal(err)
		}
		tree = filepath.Join(tree, "tree")
		if out, err := exec.Command("git", "-C", root, "worktree", "add", "--quiet", "--detach", tree, head).CombinedOutput(); err != nil {
			fatal(fmt.Errorf("git worktree add: %v: %s", err, out))
		}
		defer exec.Command("git", "-C", root, "worktree", "remove", "--force", tree).Run()
		dir = tree
		ch, err = changeBetween(root, base, head)
		if err != nil {
			fatal(err)
		}
	} else {
		base := *baseFlag
		if base == "" {
			base = baseOf(root)
		}
		if base == "" {
			fatal(fmt.Errorf("no commit to review against: the default branch could not be found. Name one with -base"))
		}
		ch, err = changeBetween(root, rev(root, base), rev(root, "HEAD"))
		if err != nil {
			fatal(err)
		}
	}

	rv := Review{Repo: repo.Name, Mode: mode, Model: set.Model, Change: ch}
	if len(ch.Code) == 0 {
		fmt.Printf("review: %s: the change touches no file the design accounts for. Nothing to review.\n", repo.Name)
		if *outFlag != "" {
			write(*outFlag, rv.Markdown())
		}
		return
	}
	spines := touched(repo, ch.Code)
	text, handed := compose(string(prompt), doc, repo, spines, ch)
	rv.Handed = handed
	fmt.Printf("review: %s: %d file(s) changed, read against %s, model %s\n", repo.Name, len(ch.Code), strings.Join(handed, ", "), set.Model)

	reply, err := session.Claude(*claudeFlag, dir, "Read", "Grep", "Glob")(set.Model, text)
	rv.Reply = reply
	if err != nil {
		rv.Err = err
	} else if _, found := verdictOf(reply, set.Verdict); !found {
		rv.Err = fmt.Errorf("the reply ends with no %q line: the change was not reviewed", set.Verdict)
	} else {
		rv.Findings = judge(parse(reply), defined(repo, spines), ch)
	}

	fmt.Print(rv.Text())
	if *outFlag != "" {
		write(*outFlag, rv.Markdown())
	}
	switch {
	case rv.Err != nil:
		os.Exit(2)
	case rv.Refused() && mode == "required":
		os.Exit(1)
	}
}

func write(path, s string) {
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "review:", err)
	os.Exit(2)
}

func git(root string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	return string(out), err
}

func rev(root, name string) string {
	out, err := git(root, "rev-parse", "--verify", "--quiet", name+"^{commit}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// baseOf is the commit this change branched from: the merge base of HEAD and
// the default branch as the remote last gave it. HARNESS_BASE names another
// ref.
func baseOf(root string) string {
	head, _ := git(root, "symbolic-ref", "-q", "refs/remotes/origin/HEAD")
	for _, ref := range []string{os.Getenv("HARNESS_BASE"), strings.TrimSpace(head), "refs/remotes/origin/main", "refs/remotes/origin/master"} {
		if ref == "" {
			continue
		}
		if base, err := git(root, "merge-base", "HEAD", ref); err == nil && strings.TrimSpace(base) != "" {
			return strings.TrimSpace(base)
		}
	}
	return ""
}

// isDesign reports whether a path is one of the design's own documents: the
// rules, not the code held to them.
func isDesign(p string) bool { return strings.HasPrefix(p, "design/") }

// changeBetween reads a change from git: what it touches, what its commits
// say, the notes it adds and its diff.
func changeBetween(root, base, head string) (Change, error) {
	ch := Change{Base: base, Head: head, Notes: map[string]string{}}
	if base == "" || head == "" {
		return ch, fmt.Errorf("the change's two commits could not be read")
	}
	names, err := git(root, "diff", "--name-only", "-z", base, head)
	if err != nil {
		return ch, fmt.Errorf("git diff: %w", err)
	}
	for _, p := range strings.Split(strings.TrimRight(names, "\x00"), "\x00") {
		if p == "" {
			continue
		}
		ch.Paths = append(ch.Paths, p)
		if !isDesign(p) {
			ch.Code = append(ch.Code, p)
		} else if strings.HasPrefix(p, "design/changes/") && strings.HasSuffix(p, ".md") {
			if note, err := git(root, "show", head+":"+p); err == nil {
				ch.Notes[p] = note
			}
		}
	}
	subjects, _ := git(root, "log", "--format=%s", base+".."+head)
	for _, s := range strings.Split(strings.TrimSpace(subjects), "\n") {
		if s != "" {
			ch.Subjects = append(ch.Subjects, s)
		}
	}
	// The diff is handed over a file at a time, so that when it does not all
	// fit the session is told exactly which files it must read for itself.
	b := &strings.Builder{}
	for _, p := range ch.Code {
		d, err := git(root, "diff", "-U8", base, head, "--", p)
		if err != nil {
			return ch, fmt.Errorf("git diff %s: %w", p, err)
		}
		if b.Len()+len(d) > maxDiff {
			ch.Withheld = append(ch.Withheld, p)
			continue
		}
		b.WriteString(d)
	}
	ch.Diff = b.String()
	return ch, nil
}

// touched are the spines of the areas the changed files are in, in the
// design's order.
func touched(repo *design.Repo, paths []string) []*design.Spine {
	in := map[string]bool{}
	for _, p := range paths {
		for _, a := range repo.AreasOf(p) {
			in[a] = true
		}
	}
	var out []*design.Spine
	for i := range repo.Spines {
		sp := &repo.Spines[i]
		if in[sp.Name] && sp.Err == nil && !design.IsSkeleton(sp.Doc) {
			out = append(out, sp)
		}
	}
	return out
}

// checkedBy are the rules a machine already holds the code to, by the
// document that states them.
func checkedBy(repo *design.Repo, spines []*design.Spine) []string {
	var out []string
	for _, r := range repo.Design.Rules {
		out = append(out, r.ID)
	}
	for _, sp := range spines {
		for _, r := range sp.Rules {
			out = append(out, sp.Name+"/"+r.ID)
		}
	}
	return out
}

// compose is the whole of what the session is given, and the documents it is
// made of.
func compose(prompt, doc string, repo *design.Repo, spines []*design.Spine, ch Change) (string, []string) {
	handed := []string{design.DocPath}
	b := &strings.Builder{}
	b.WriteString(strings.TrimRight(prompt, "\n"))
	b.WriteString("\n\n# The design: " + design.DocPath + "\n\n")
	b.WriteString(strings.TrimSpace(doc))
	b.WriteString("\n")
	for _, sp := range spines {
		handed = append(handed, sp.Path)
		fmt.Fprintf(b, "\n---\n\n# The spine of the area `%s`: %s\n\nIts rules bind the files under %s. Cite one of its rules as `%s/<id>`.\n\n", sp.Name, sp.Path, strings.Join(sp.Files, ", "), sp.Name)
		b.WriteString(strings.TrimSpace(sp.Doc))
		b.WriteString("\n")
	}
	b.WriteString("\n---\n\n# Checked by machine\n\n")
	if checked := checkedBy(repo, spines); len(checked) > 0 {
		b.WriteString("A check already holds the code to these rules: " + strings.Join(checked, ", ") + ".\n")
	} else {
		b.WriteString("No rule here has a check of its own. Every rule is yours to read.\n")
	}
	b.WriteString("\n---\n\n# The change\n\n")
	if len(ch.Subjects) > 0 {
		b.WriteString("Its commits, newest first:\n\n")
		for _, s := range ch.Subjects {
			b.WriteString("- " + s + "\n")
		}
		b.WriteString("\n")
	}
	var notes []string
	for p := range ch.Notes {
		notes = append(notes, p)
	}
	sort.Strings(notes)
	for _, p := range notes {
		fmt.Fprintf(b, "Its design note, `%s`:\n\n%s\n\n", p, strings.TrimSpace(ch.Notes[p]))
	}
	b.WriteString("The files it touches:\n\n")
	for _, p := range ch.Paths {
		b.WriteString("- " + p + "\n")
	}
	if len(ch.Withheld) > 0 {
		b.WriteString("\nThe diff of these files did not fit and is not below. Read each of them as it now stands:\n\n")
		for _, p := range ch.Withheld {
			b.WriteString("- " + p + "\n")
		}
	}
	b.WriteString("\nIts diff:\n\n")
	b.WriteString(ch.Diff)
	return b.String(), handed
}

// verdictOf reads the verdict from the last non-empty line of a reply.
func verdictOf(reply, prefix string) (pass, found bool) {
	lines := strings.Split(strings.TrimSpace(reply), "\n")
	last := strings.Trim(strings.TrimSpace(lines[len(lines)-1]), "`*")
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

var (
	// A finding is a line that opens with its kind. A rule's id may carry
	// the name of its area. The path ends at a colon and a line, or at the
	// dash before the reason.
	withRule = regexp.MustCompile(`^(BREACH|UNSURE)\s+((?:[A-Za-z0-9._-]+/)?(?:INV|ADR)-\d+)\s+(\S+?)(?::(\d+(?:-\d+)?))?\s+(?:—|–|-)\s+(.+)$`)
	noRule   = regexp.MustCompile(`^(UNSTATED)\s+(\S+?)(?::(\d+(?:-\d+)?))?\s+(?:—|–|-)\s+(.+)$`)
)

// parse reads the findings out of a reply. Nothing inside a code fence is
// skipped: a session may well fence its findings, as the prompt shows them.
func parse(reply string) []Finding {
	var out []Finding
	for _, line := range strings.Split(reply, "\n") {
		line = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "-*> "))
		line = strings.Trim(line, "`")
		if m := withRule.FindStringSubmatch(line); m != nil {
			out = append(out, Finding{Kind: m[1], ID: m[2], Path: strings.Trim(m[3], "`"), Line: m[4], Why: m[5]})
		} else if m := noRule.FindStringSubmatch(line); m != nil {
			out = append(out, Finding{Kind: m[1], Path: strings.Trim(m[2], "`"), Line: m[3], Why: m[4]})
		}
	}
	return out
}

// defined are the ids the session was handed: the design's bare, and each
// spine's both bare and under its area's name.
func defined(repo *design.Repo, spines []*design.Spine) map[string]bool {
	ids := map[string]bool{}
	for id := range design.Definitions(repo.Body) {
		ids[id] = true
		ids[repo.Name+"/"+id] = true
	}
	for _, sp := range spines {
		for id := range design.Definitions(sp.Body) {
			ids[id] = true
			ids[sp.Name+"/"+id] = true
		}
	}
	return ids
}

var (
	overruledHead = regexp.MustCompile(`(?i)^#{1,6}\s+(?:the\s+)?overruled\b`)
	overruledItem = regexp.MustCompile(`^\s*[-*]\s+((?:[A-Za-z0-9._-]+/)?(?:INV|ADR)-\d+)\s*(?:\x60([^\x60]+)\x60|(\S+\.\S+))?\s*(?::|—|–|-)\s*(.+)$`)
)

// Overrule is one finding a person has let stand, in the change's note: a
// rule, the file where it is given, and the reason.
type Overrule struct{ ID, Path, Reason string }

// overruled reads the section Overruled of each note of the change. An item
// with no reason overrules nothing.
func overruled(notes map[string]string) []Overrule {
	var out []Overrule
	for _, note := range notes {
		in := false
		for _, line := range strings.Split(note, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "#") {
				in = overruledHead.MatchString(strings.TrimSpace(line))
				continue
			}
			if !in {
				continue
			}
			if m := overruledItem.FindStringSubmatch(line); m != nil && strings.TrimSpace(m[4]) != "" {
				out = append(out, Overrule{ID: m[1], Path: m[2] + m[3], Reason: strings.TrimSpace(m[4])})
			}
		}
	}
	return out
}

// bare is an id without the name of its document.
func bare(id string) string {
	if i := strings.LastIndex(id, "/"); i >= 0 {
		return id[i+1:]
	}
	return id
}

// judge decides which findings count. A breach counts when its rule is one
// the session was handed and its file is one the change touches; otherwise
// the session has cited what is not there, and that refuses nothing. A
// breach the change's note overrules, with a reason, is said and stands.
func judge(found []Finding, ids map[string]bool, ch Change) []Finding {
	in := map[string]bool{}
	for _, p := range ch.Paths {
		in[p] = true
	}
	over := overruled(ch.Notes)
	for i := range found {
		f := &found[i]
		if f.Kind != "BREACH" {
			continue
		}
		switch {
		case !ids[f.ID]:
			f.Unanchored = "the design and the spines handed over define no " + f.ID
		case !in[f.Path]:
			f.Unanchored = f.Path + " is not a file this change touches"
		}
		for _, o := range over {
			if bare(o.ID) == bare(f.ID) && (o.Path == "" || o.Path == f.Path) {
				f.Overruled = o.Reason
			}
		}
	}
	return found
}

func where(f Finding) string {
	if f.Line != "" {
		return f.Path + ":" + f.Line
	}
	return f.Path
}

// Text is the review as the terminal shows it.
func (r Review) Text() string {
	b := &strings.Builder{}
	if r.Err != nil {
		fmt.Fprintf(b, "review: NOT REVIEWED: %v\n", r.Err)
		if strings.TrimSpace(r.Reply) != "" {
			b.WriteString(indent(r.Reply))
		}
		return b.String()
	}
	for _, f := range r.Findings {
		switch {
		case f.Counts():
			fmt.Fprintf(b, "FAIL  %s: %s: %s\n", f.ID, where(f), f.Why)
		case f.Kind == "BREACH" && f.Overruled != "":
			fmt.Fprintf(b, "WARN  %s: %s: %s (overruled in the change's note: %s)\n", f.ID, where(f), f.Why, f.Overruled)
		case f.Kind == "BREACH":
			fmt.Fprintf(b, "WARN  the session cited what it was not given, so this refuses nothing: %s: %s: %s (%s)\n", f.ID, where(f), f.Why, f.Unanchored)
		case f.Kind == "UNSURE":
			fmt.Fprintf(b, "WARN  unsure, %s: %s: %s\n", f.ID, where(f), f.Why)
		default:
			fmt.Fprintf(b, "WARN  the design does not say this: %s: %s\n", where(f), f.Why)
		}
	}
	switch {
	case r.Refused() && r.Mode == "required":
		b.WriteString("review: REFUSED. The change breaks a rule the design states. Three ways on: change the code; amend the rule in the design, in this change, with the reason; or, where the review is wrong, list the finding under a heading Overruled in the change's note, as `- INV-012 path/to/file: why`, and it stands on the record.\n")
	case r.Refused():
		b.WriteString("review: the change breaks a rule the design states. The design says review: advice, so nothing is refused.\n")
	default:
		b.WriteString("review: OK. The change breaks no rule the design states.\n")
	}
	return b.String()
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n    ") + "\n"
}

// Markdown is the review for a pull request.
func (r Review) Markdown() string {
	b := &strings.Builder{}
	head := "passed"
	switch {
	case r.Err != nil:
		head = "could not be made"
	case len(r.Change.Code) == 0:
		head = "had nothing to read: the change touches no file the design accounts for"
	case r.Refused() && r.Mode == "required":
		head = "refused the change"
	case r.Refused():
		head = "found a breach (advice)"
	}
	fmt.Fprintf(b, "## Review against the design: %s\n\n", head)
	if r.Err != nil {
		fmt.Fprintf(b, "%v\n", r.Err)
		return b.String()
	}
	if len(r.Change.Code) == 0 {
		return b.String()
	}
	fmt.Fprintf(b, "%d file(s) read against %s, by %s.\n\n", len(r.Change.Code), strings.Join(r.Handed, ", "), r.Model)
	if len(r.Findings) > 0 {
		b.WriteString("| | Rule | Where | What |\n|---|---|---|---|\n")
		for _, f := range r.Findings {
			kind := map[string]string{"UNSTATED": "not in the design", "UNSURE": "unsure"}[f.Kind]
			switch {
			case f.Counts():
				kind = "**breach**"
			case f.Kind == "BREACH" && f.Overruled != "":
				kind = "overruled: " + f.Overruled
			case f.Kind == "BREACH":
				kind = "not counted: " + f.Unanchored
			}
			fmt.Fprintf(b, "| %s | %s | `%s` | %s |\n", kind, f.ID, where(f), strings.ReplaceAll(f.Why, "|", "\\|"))
		}
		b.WriteString("\n")
	}
	b.WriteString("<details>\n<summary>What the session said</summary>\n\n")
	b.WriteString(strings.TrimSpace(r.Reply))
	b.WriteString("\n\n</details>\n")
	return b.String()
}
