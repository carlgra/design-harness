package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"harness/internal/design"
	"harness/internal/session"
)

// A CHANGE TO A DESIGN IS READ COLD BEFORE IT IS PUSHED. `coldread -changed
// <base>` finds each design document the change alters, the design itself or
// an area's spine, and puts the comprehension question to a session with no
// memory for each: the design alone, or the design and that one spine. A
// document a stranger cannot explain refuses the push, where the design says
// `coldread: required`, which it does unless it says otherwise.
//
// The command still judges nothing. The verdict is the session's last line.
// What it adds is which documents to ask about, and a memory: each answer is
// kept under git's own directory by what the session was handed, so a text
// that passed is not paid for twice, and a text that passes after it was
// refused is said to have been.

// Reading is one changed document and what a session made of it.
type Reading struct {
	// Path is the document that changed; Spine its area, empty for the design.
	Path, Spine string
	// Files are what the session was handed.
	Files []string
	// Skipped says why no session was asked, when none was.
	Skipped string
	// Pass is the verdict; Reply the session's reasons; Model who answered.
	Pass  bool
	Reply string
	Model string
	// Err is a session that could not be run: not a verdict.
	Err error
	// Kept is true when the pass is one remembered for this same text.
	Kept bool
	// Refused is how often this same text was refused before.
	Refused int
}

// Kept is one answer remembered: what was handed, by its hash, and the verdict.
type Kept struct {
	Key  string `json:"key"`
	Path string `json:"path"`
	Pass bool   `json:"pass"`
}

// changedDocs are the design documents that differ between base and the
// working tree's HEAD in what a person approved, and still exist: the design, and each spine the design
// names. A spine the design does not name is the checker's to refuse.
func changedDocs(root, base string, repo *design.Repo) ([]Reading, error) {
	out, err := exec.Command("git", "-C", root, "diff", "--name-only", base, "HEAD", "--", design.DocPath, design.SpinesDir).Output()
	if err != nil {
		return nil, fmt.Errorf("what the change does to the design could not be read from git (base %s): %w", base, err)
	}
	var docs []Reading
	for _, p := range strings.Fields(string(out)) {
		now, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			continue
		}
		// A document whose lists of files and tests alone changed is as a
		// person approved it: a change to code keeps those lists true, and is
		// not held up by a reading of words it did not write.
		if was, err := exec.Command("git", "-C", root, "show", base+":"+p).Output(); err == nil && design.Essence(string(was)) == design.Essence(string(now)) {
			continue
		}
		if p == design.DocPath {
			docs = append(docs, Reading{Path: p})
			continue
		}
		for _, a := range repo.Design.Spines {
			if design.SpinePath(a.Name) == p {
				docs = append(docs, Reading{Path: p, Spine: a.Name})
			}
		}
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].Path < docs[j].Path })
	return docs, nil
}

// keptPath is where a repository keeps its answers: in git's own directory,
// shared by every worktree, and never committed.
func keptPath(root string) string {
	out, err := exec.Command("git", "-C", root, "rev-parse", "--git-common-dir").Output()
	if err != nil {
		return ""
	}
	dir := strings.TrimSpace(string(out))
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return filepath.Join(dir, "harness-coldreads.jsonl")
}

// keptFor is what was said before of this same text: whether it ever passed,
// and how often it was refused.
func keptFor(path, key string) (passed bool, refused int) {
	f, err := os.Open(path)
	if err != nil {
		return false, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var k Kept
		if json.Unmarshal(sc.Bytes(), &k) != nil || k.Key != key {
			continue
		}
		if k.Pass {
			passed = true
		} else {
			refused++
		}
	}
	return passed, refused
}

func keep(path string, k Kept) {
	if path == "" {
		return
	}
	b, err := json.Marshal(k)
	if err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(append(b, '\n'))
}

// keyOf names exactly what a session is asked: the model and every byte it is
// handed. A changed prompt, model or document is a different question.
func keyOf(model, asked string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(model+"\x00"+asked)))[:32]
}

// readChanged asks about each document, each of its own session, at once.
// kept is the file of earlier answers, "" for none.
func readChanged(repo *design.Repo, main string, docs []Reading, t test, s session.Settings, r session.Runner, kept string) []Reading {
	var wg sync.WaitGroup
	for i := range docs {
		d := &docs[i]
		// A skeleton nobody has drafted is not a design yet, and adopting
		// the method pushes one. Every other document is read.
		if why := skeleton(repo, main, d.Spine); why != "" {
			d.Skipped = why
			continue
		}
		head, files, err := handed(repo, main, d.Spine)
		if err != nil {
			d.Err = err
			continue
		}
		d.Files, d.Model = files, s.Model
		asked := compose(t, head, "")
		key := keyOf(s.Model, asked)
		passed, refused := keptFor(kept, key)
		d.Refused = refused
		if passed {
			d.Pass, d.Kept = true, true
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			reply, err := r(s.Model, asked)
			d.Reply = reply
			if err != nil {
				d.Err = err
				return
			}
			// A reply that does not end in the form is not a pass, and it
			// is an answer: the session ran.
			d.Pass, _ = parseVerdict(reply, s.Verdict)
			keep(kept, Kept{Key: key, Path: d.Path, Pass: d.Pass})
		}()
	}
	wg.Wait()
	return docs
}

// skeleton says which document is still the skeleton adoption wrote, or "".
func skeleton(repo *design.Repo, main, spine string) string {
	if design.IsSkeleton(main) {
		return design.DocPath + " is still a skeleton nobody has drafted"
	}
	if sp := repo.Spine(spine); spine != "" && sp != nil && design.IsSkeleton(sp.Doc) {
		return sp.Path + " is still a skeleton nobody has drafted"
	}
	return ""
}

// standIn is true where the sessions are run by something that is not the
// claude tool, which is said wherever a verdict is.
func standIn(claude string) bool { return filepath.Base(claude) != "claude" }

// outcome is what the readings come to: 0 every document read passed, 1 one
// was refused, 2 one could not be read at all.
func outcome(docs []Reading) int {
	code := 0
	for _, d := range docs {
		switch {
		case d.Skipped != "":
		case d.Err != nil:
			return 2
		case !d.Pass:
			code = 1
		}
	}
	return code
}

func (d Reading) headline() string {
	switch {
	case d.Skipped != "":
		return d.Path + ": not read (" + d.Skipped + ")"
	case d.Err != nil:
		return fmt.Sprintf("%s: could not be read (%v)", d.Path, d.Err)
	case d.Pass && d.Kept:
		return d.Path + ": PASS (this same text passed before; not asked again)"
	case d.Pass:
		return d.Path + ": PASS"
	}
	return d.Path + ": FAIL"
}

// changedMarkdown is what goes on the pull request. What whoever merges most
// needs comes first: a document that failed, and a pass that came only after
// the same text was refused.
func changedMarkdown(repo, mode string, docs []Reading, stood bool) string {
	b := &strings.Builder{}
	fmt.Fprintf(b, "## Cold read of the changed design: %s\n\n", repo)
	if stood && len(docs) > 0 {
		b.WriteString("> **The sessions were not run by the claude tool.** Something was put in its place, so these verdicts are not a cold read.\n\n")
	}
	if len(docs) == 0 {
		b.WriteString("The change alters no design document, so none was read.\n")
		return b.String()
	}
	fmt.Fprintf(b, "Each design document the change alters was handed to a session with no memory, which was asked to explain the repository from it alone (`coldread: %s`).\n\n", mode)
	for _, d := range docs {
		if d.Pass && d.Refused > 0 {
			fmt.Fprintf(b, "> **%s passed after this same text was refused %d time(s).** Nothing in it changed between the answers; read it before merging.\n\n", d.Path, d.Refused)
		}
	}
	order := append([]Reading(nil), docs...)
	sort.SliceStable(order, func(i, j int) bool { return rank(order[i]) < rank(order[j]) })
	for _, d := range order {
		// What a session said of a document that passed is not kept here:
		// a pull request's description has a limit, and a change to several
		// documents went past it. A failure is given whole.
		if d.Skipped != "" || d.Pass || strings.TrimSpace(d.Reply) == "" {
			fmt.Fprintf(b, "- **%s**\n", d.headline())
			continue
		}
		open := ""
		if !d.Pass {
			open = " open"
		}
		fmt.Fprintf(b, "<details%s>\n<summary><b>%s</b> · model %s · handed `%s`</summary>\n\n%s\n\n</details>\n\n", open, d.headline(), d.Model, strings.Join(d.Files, "` and `"), strings.TrimSpace(d.Reply))
	}
	return b.String()
}

func rank(d Reading) int {
	switch {
	case d.Err != nil:
		return 0
	case d.Skipped == "" && !d.Pass:
		return 1
	case d.Skipped != "":
		return 3
	}
	return 2
}

// changed is `coldread -changed <base>`, and it ends the command: 0 to let
// the push go, 1 to refuse it, 2 when a document could not be read.
func changed(root string, repo *design.Repo, main, harness, base, out, claude string) {
	mode := repo.Design.ColdRead()
	write := func(text string) {
		if out == "" {
			return
		}
		p, _ := design.Abs(out)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			fatal(err)
		}
	}
	if mode == "off" {
		fmt.Println("coldread: the design says coldread: off; no session was started.")
		write("")
		return
	}
	docs, err := changedDocs(root, base, repo)
	if err != nil {
		fatal(err)
	}
	if len(docs) == 0 {
		fmt.Println("coldread: the change alters no design document; no session was started.")
		write("")
		return
	}
	s, err := loadSettings(harness)
	if err != nil {
		fatal(err)
	}
	tests, err := loadTests(harness, "comprehension")
	if err != nil {
		fatal(err)
	}
	fmt.Printf("coldread: %s: %d changed design document(s), each read by a session with no memory, model %s\n", repo.Name, len(docs), s.Model)
	docs = readChanged(repo, main, docs, tests[0], s, session.Claude(claude, os.TempDir()), keptPath(root))
	for _, d := range docs {
		fmt.Println()
		fmt.Println(d.headline())
		if !d.Pass && d.Skipped == "" && strings.TrimSpace(d.Reply) != "" {
			fmt.Println(indent(strings.TrimSpace(d.Reply)))
		}
		if d.Pass && d.Refused > 0 {
			fmt.Printf("  this same text was refused %d time(s) before it passed\n", d.Refused)
		}
	}
	if standIn(claude) {
		fmt.Println("\ncoldread: the sessions were run by " + claude + ", which is not the claude tool: these verdicts are not a cold read.")
	}
	write(changedMarkdown(repo.Name, mode, docs, standIn(claude)))
	fmt.Println()
	code := outcome(docs)
	switch {
	case code == 2:
		fmt.Println("coldread: a changed design document could not be read by a session. It needs the claude command-line tool, logged in.")
	case code == 1 && mode == "advice":
		fmt.Println("coldread: a session with no memory could not explain the repository from a changed document; the reasons are above. The design says coldread: advice, so nothing is refused.")
		code = 0
	case code == 1:
		fmt.Println("coldread: a session with no memory could not explain the repository from a changed document; the reasons are above. Make the document say what it found missing, and push again.")
	default:
		fmt.Println("coldread: every changed design document was explained from its own text.")
	}
	os.Exit(code)
}
