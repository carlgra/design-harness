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
// touches and no other, and the change: its commits, the
// files and the diff. It may read the repository and write nothing. It
// answers with findings in a fixed form, each naming the rule by id and the
// file and line. The command, not the session, decides the verdict: a
// finding counts only if its id is one the design or a handed spine defines
// and its file is one the change touches. A rule the change weakens refuses
// nothing: it is put first in the pull request, for a person to review.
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
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	Kind string // BREACH, WEAKENED, UNMET, UNSTATED or UNSURE
	ID   string // the rule, where the kind names one
	Path string
	Line string
	Why  string
	// Unanchored is why a breach does not count: its rule is not one the
	// session was handed, or its file is not one the change touches.
	Unanchored string
}

// Refuses reports whether a finding is of the kind that can refuse a change:
// a rule broken.
func (f Finding) Refuses() bool { return f.Kind == "BREACH" }

// Counts reports whether a finding refuses the change.
func (f Finding) Counts() bool { return f.Refuses() && f.Unanchored == "" }

// Proposes reports whether a finding is a rule the change weakens. That
// refuses nothing: it is a proposal to change the design, and a person
// reviews it. The review's part is to put it where it cannot be missed.
func (f Finding) Proposes() bool { return f.Kind == "WEAKENED" && f.Unanchored == "" }

// Unmet reports whether a finding is code that does not yet meet a rule the
// change adds or tightens. That refuses nothing either: a rule is proposed
// before the code that meets it (ADR-0019), and the person approving the
// rule is told what code it leaves behind.
func (f Finding) Unmet() bool { return f.Kind == "UNMET" && f.Unanchored == "" }

// Change is what is reviewed.
type Change struct {
	Base, Head string
	Subjects   []string
	Paths      []string // every path it touches
	Code       []string // those the design accounts for: not the design's own documents
	Design     []string // the design and the spines, where the change alters them
	Diff       string
	Withheld   []string // files whose diff did not fit
}

// Reviewable reports whether the change has anything to read against the
// design: code, or the design itself.
func (c Change) Reviewable() bool { return len(c.Code)+len(c.Design) > 0 }

// Review is a change reviewed.
type Review struct {
	Repo     string
	Mode     string // required or advice
	Model    string
	Bin      string // the command that ran the session
	Change   Change
	Before   []Asked  // earlier answers that refused this same tree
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

// Proposal reports whether the change weakens a rule of the design.
func (r Review) Proposal() bool {
	for _, f := range r.Findings {
		if f.Proposes() {
			return true
		}
	}
	return false
}

// Ahead reports whether the change adds a rule that code does not yet meet.
func (r Review) Ahead() bool {
	for _, f := range r.Findings {
		if f.Unmet() {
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
	lastFlag := flag.Int("last", 0, "review each of the last N changes on this branch as -commit does, and say how many the review would have refused: how the review does on this repository's own history")
	casesFlag := flag.Bool("cases", false, "try the review on the kept cases under the harness's review/cases, each a change with a planted breach or a clean one beside it, and write how it did to review/cases.md")
	onlyFlag := flag.String("only", "", "with -cases: try only the cases whose name holds this, and write no results")
	wrongFlag := flag.String("wrong", "", "with -cases: a directory to write what the session said for each wrong answer")
	runsFlag := flag.Int("runs", 3, "with -cases: how many times each case is asked, to see whether the answer holds")
	recordedFlag := flag.String("recorded", "", "run no session: read a pull request's text on standard input and refuse unless it records a review of this commit")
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

	if *lastFlag > 0 {
		os.Exit(replay(root, harness, *claudeFlag, *lastFlag))
	}
	if *casesFlag {
		os.Exit(tryCases(harness, string(prompt), set, *claudeFlag, *runsFlag, *onlyFlag, *wrongFlag))
	}
	if *recordedFlag != "" {
		if mode != "required" {
			fmt.Printf("review: the design says review: %s. No record of a review is asked for.\n", mode)
			return
		}
		head := rev(root, *recordedFlag)
		if head == "" {
			fatal(fmt.Errorf("%s: no such commit here", *recordedFlag))
		}
		text, err := io.ReadAll(os.Stdin)
		if err != nil {
			fatal(err)
		}
		if err := recorded(root, string(text), head, rev(root, *baseFlag), set.Model); err != nil {
			fmt.Fprintf(os.Stderr, "review: REFUSED: %v.\nPush the branch with harness/safe-push, which reviews it and records the review here.\n", err)
			os.Exit(1)
		}
		fmt.Printf("review: OK. The pull request records a review of %s that passed, by %s.\n", short(head), set.Model)
		return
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

	rv := Review{Repo: repo.Name, Mode: mode, Model: set.Model, Bin: *claudeFlag, Change: ch}
	if !ch.Reviewable() {
		fmt.Printf("review: %s: the change touches no file the design accounts for, and not the design. Nothing to review.\n", repo.Name)
		if *outFlag != "" {
			write(*outFlag, rv.Markdown())
		}
		return
	}
	spines := touched(repo, ch)
	text, handed := compose(string(prompt), doc, repo, spines, ch)
	rv.Handed = handed
	fmt.Printf("review: %s: %d file(s) changed, read against %s, model %s\n", repo.Name, len(ch.Code)+len(ch.Design), strings.Join(handed, ", "), set.Model)
	if rv.By() != byClaude {
		fmt.Printf("review: the session is run by %s, not the claude tool. The review's record says so, and the check on the server does not take it for a review.\n", rv.Bin)
	}

	ask(&rv, session.Claude(*claudeFlag, dir, "Read", "Grep", "Glob"), set, text, defined(repo, spines))
	// A past commit is read to learn how the review does, not to pass a
	// change, so its answer is not kept.
	if rv.Err == nil && *commitFlag == "" {
		log := askedPath(root)
		tree, _ := git(root, "rev-parse", ch.Head+"^{tree}")
		tree = strings.TrimSpace(tree)
		if !rv.Refused() {
			rv.Before = refusedBefore(log, tree)
		}
		a := Asked{Tree: tree, Verdict: "pass"}
		if rv.Refused() {
			a.Verdict = "refused"
		}
		for _, f := range rv.Findings {
			if f.Counts() {
				a.Findings = append(a.Findings, fmt.Sprintf("%s %s: %s", f.ID, where(f), f.Why))
			}
		}
		remember(log, a)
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

// ask puts the change to a session and reads what it found. The session
// reports; what counts is decided here.
func ask(rv *Review, run session.Runner, set session.Settings, text string, ids map[string]bool) {
	reply, err := run(set.Model, text)
	rv.Reply = reply
	if err != nil {
		rv.Err = err
	} else if _, found := verdictOf(reply, set.Verdict); !found {
		rv.Err = fmt.Errorf("the reply ends with no %q line: the change was not reviewed", set.Verdict)
	} else {
		rv.Findings = judge(parse(reply), ids, rv.Change)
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

// isRules reports whether a path is a document that states rules: the design
// or a spine.
func isRules(p string) bool {
	return p == design.DocPath || (strings.HasPrefix(p, "design/spines/") && strings.HasSuffix(p, ".md"))
}

// changeBetween reads a change from git: what it touches, what its commits
// say and its diff.
func changeBetween(root, base, head string) (Change, error) {
	ch := Change{Base: base, Head: head}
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
		} else if isRules(p) {
			ch.Design = append(ch.Design, p)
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
	// The design's own diff goes first: it is small, and it is what a rule
	// weakened is read from.
	b := &strings.Builder{}
	for _, p := range append(append([]string{}, ch.Design...), ch.Code...) {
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

// touched are the spines of the areas the changed files are in, and the
// spines the change itself alters, in the design's order.
func touched(repo *design.Repo, ch Change) []*design.Spine {
	in := map[string]bool{}
	for _, p := range ch.Code {
		for _, a := range repo.AreasOf(p) {
			in[a] = true
		}
	}
	altered := map[string]bool{}
	for _, p := range ch.Design {
		altered[p] = true
	}
	var out []*design.Spine
	for i := range repo.Spines {
		sp := &repo.Spines[i]
		if (in[sp.Name] || altered[sp.Path]) && sp.Err == nil && !design.IsSkeleton(sp.Doc) {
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
	withRule = regexp.MustCompile(`^(BREACH|WEAKENED|UNMET|UNSURE)\s+((?:[A-Za-z0-9._-]+/)?(?:INV|ADR)-\d+)\s+(\S+?)(?::(\d+(?:-\d+)?))?\s+(?:—|–|-)\s+(.+)$`)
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

// bare is an id without the name of its document.
func bare(id string) string {
	if i := strings.LastIndex(id, "/"); i >= 0 {
		return id[i+1:]
	}
	return id
}

// judge decides which findings count. A breach counts when its rule is one
// the session was handed and its file is one the change touches; otherwise
// the session has cited what is not there, and that refuses nothing. A rule
// weakened is a proposal when the document it is said of is one the change
// alters. Nothing the author of a change writes lets a finding stand: the
// code is changed, or the rule is, and a change to a rule is a person's to
// review.
func judge(found []Finding, ids map[string]bool, ch Change) []Finding {
	in := map[string]bool{}
	for _, p := range ch.Paths {
		in[p] = true
	}
	for i := range found {
		f := &found[i]
		switch f.Kind {
		case "BREACH":
			switch {
			case !ids[f.ID]:
				f.Unanchored = "the design and the spines handed over define no " + f.ID
			case !in[f.Path]:
				f.Unanchored = f.Path + " is not a file this change touches"
			}
		case "WEAKENED":
			// The rule may be gone altogether, so its id need not be
			// defined now. The document must be one the change alters.
			if !in[f.Path] || !isRules(f.Path) {
				f.Unanchored = f.Path + " is not the design or a spine as this change alters it"
			}
		case "UNMET":
			// The rule is one the change adds or tightens, so it is
			// defined now, in a document the change alters.
			switch {
			case !ids[f.ID]:
				f.Unanchored = "the design and the spines handed over define no " + f.ID
			case !in[f.Path] || !isRules(f.Path):
				f.Unanchored = f.Path + " is not the design or a spine as this change alters it"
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
		case f.Proposes():
			fmt.Fprintf(b, "NOTE  the change weakens %s, which a person reviews: %s: %s\n", f.ID, where(f), f.Why)
		case f.Unmet():
			fmt.Fprintf(b, "NOTE  code does not yet meet %s, which the change adds or tightens: %s: %s\n", f.ID, where(f), f.Why)
		case f.Refuses() || f.Kind == "WEAKENED" || f.Kind == "UNMET":
			fmt.Fprintf(b, "WARN  the session cited what it was not given, so this counts for nothing: %s: %s: %s (%s)\n", f.ID, where(f), f.Why, f.Unanchored)
		case f.Kind == "UNSURE":
			fmt.Fprintf(b, "WARN  unsure, %s: %s: %s\n", f.ID, where(f), f.Why)
		default:
			fmt.Fprintf(b, "WARN  the design does not say this: %s: %s\n", where(f), f.Why)
		}
	}
	if n := len(r.Before); n > 0 {
		fmt.Fprintf(b, "WARN  this same code was refused %d time(s) before, and passes now with no line changed. The pull request says so.\n", n)
	}
	switch {
	case r.Refused() && r.Mode == "required":
		b.WriteString("review: REFUSED. The change breaks a rule the design states. Two ways on: change the code so that it keeps the rule; or, where it is the rule that is wrong, propose a change to it in a pull request of its own, which a person approves before code is written against it.\n")
	case r.Refused():
		b.WriteString("review: the change breaks a rule the design states. The design says review: advice, so nothing is refused.\n")
	case r.Proposal():
		b.WriteString("review: the change breaks no rule the design states, and it weakens one or more. That is a proposal to change the design: the pull request says so first, and a person reviews it.\n")
	case r.Ahead():
		b.WriteString("review: the change breaks no rule the design states, and it adds a rule that code does not yet meet. The pull request names that code first, for the person who approves the rule.\n")
	default:
		b.WriteString("review: OK. The change breaks no rule the design states.\n")
	}
	return b.String()
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n    ") + "\n"
}

func cell(s string) string { return strings.ReplaceAll(s, "|", "\\|") }

// Markdown is the review for a pull request. What whoever merges must see
// comes first: that the session was not the claude tool, that the change
// proposes to weaken a rule, that the same code was refused before. Its last line is the review's record.
func (r Review) Markdown() string {
	b := &strings.Builder{}
	head := "passed"
	switch {
	case r.Err != nil:
		head = "could not be made"
	case !r.Change.Reviewable():
		head = "had nothing to read: the change touches no file the design accounts for, and not the design"
	case r.Refused() && r.Mode == "required":
		head = "refused the change"
	case r.Refused():
		head = "found a breach (advice)"
	}
	fmt.Fprintf(b, "## Review against the design: %s\n\n", head)
	if r.Err != nil {
		fmt.Fprintf(b, "%v\n\n%s\n", r.Err, r.Marker())
		return b.String()
	}
	if !r.Change.Reviewable() {
		b.WriteString(r.Marker() + "\n")
		return b.String()
	}
	if r.By() != byClaude {
		fmt.Fprintf(b, "> **The session was run by `%s`, put in place of the claude tool. This is not a review by %s.**\n\n", r.Bin, r.Model)
	}
	var weak []Finding
	for _, f := range r.Findings {
		if f.Proposes() {
			weak = append(weak, f)
		}
	}
	if len(weak) > 0 {
		fmt.Fprintf(b, "> **This change proposes to weaken %d rule(s) of the design. A person must review that before it is merged.**\n", len(weak))
		for _, f := range weak {
			fmt.Fprintf(b, "> - %s at `%s`: %s\n", f.ID, where(f), f.Why)
		}
		b.WriteString("\n")
	}
	var unmet []Finding
	for _, f := range r.Findings {
		if f.Unmet() {
			unmet = append(unmet, f)
		}
	}
	if len(unmet) > 0 {
		fmt.Fprintf(b, "> **This change adds or tightens %d rule(s) that code does not yet meet. Approving it approves the rule ahead of that code.**\n", len(unmet))
		for _, f := range unmet {
			fmt.Fprintf(b, "> - %s at `%s`: %s\n", f.ID, where(f), f.Why)
		}
		b.WriteString("\n")
	}
	if n := len(r.Before); n > 0 {
		fmt.Fprintf(b, "> **This same code was refused %d time(s) before it passed, with no line changed.** What was said then:\n", n)
		for _, a := range r.Before {
			for _, f := range a.Findings {
				fmt.Fprintf(b, "> - %s\n", f)
			}
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(b, "%d file(s) read against %s, by %s.\n\n", len(r.Change.Code)+len(r.Change.Design), strings.Join(r.Handed, ", "), r.Model)
	if len(r.Findings) > 0 {
		b.WriteString("| | Rule | Where | What |\n|---|---|---|---|\n")
		for _, f := range r.Findings {
			kind := map[string]string{"UNSTATED": "not in the design", "UNSURE": "unsure"}[f.Kind]
			switch {
			case f.Counts():
				kind = "**breach**"
			case f.Proposes():
				kind = "**weakens the rule: for a person to review**"
			case f.Unmet():
				kind = "**code does not yet meet the rule: for a person to review**"
			case f.Refuses() || f.Kind == "WEAKENED" || f.Kind == "UNMET":
				kind = "not counted: " + f.Unanchored
			}
			fmt.Fprintf(b, "| %s | %s | `%s` | %s |\n", cell(kind), f.ID, where(f), cell(f.Why))
		}
		b.WriteString("\n")
	}
	b.WriteString("<details>\n<summary>What the session said</summary>\n\n")
	b.WriteString(strings.TrimSpace(r.Reply))
	b.WriteString("\n\n</details>\n\n")
	b.WriteString(r.Marker() + "\n")
	return b.String()
}
