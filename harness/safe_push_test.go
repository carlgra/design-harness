// Package harness holds no code of its own: the commands are under cmd/ and
// what they share under internal/. This file is here to walk safe-push, the
// script beside it, against a remote that is thrown away.
package harness

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// project is a repository with a design that passes, cloned from a bare
// remote whose main has one commit: what safe-push expects to find.
type project struct {
	reviewer string // the script that stands in for the session that reviews
	t        *testing.T
	dir      string
	remote   string
	script   string
	// extra is added to the environment of everything the project runs.
	extra []string
}

func newProject(t *testing.T, frontmatter string) *project {
	t.Helper()
	return newProjectAt(t, frontmatter, "remote.git")
}

// newProjectAt is newProject with the remote at a path of the caller's
// choosing under the temporary directory: one that reads as a GitHub address
// is how a test stands in for a repository there.
func newProjectAt(t *testing.T, frontmatter, remote string) *project {
	t.Helper()
	return newProjectOf(t, "---\nfiles:\n  - app/**\n"+frontmatter+"---\n\n# work\n\n## Scope\n\nA thing to push.\n", remote)
}

// newProjectOf is a project whose default branch already has this design:
// the design a person approved, which a change to code is then held to.
func newProjectOf(t *testing.T, doc, remote string) *project {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	script, err := filepath.Abs("safe-push")
	if err != nil {
		t.Fatal(err)
	}
	tmp, _ := filepath.EvalSymlinks(t.TempDir())
	p := &project{t: t, dir: filepath.Join(tmp, "work"), remote: filepath.Join(tmp, filepath.FromSlash(remote)), script: script}
	// No test starts a real session: the reviewer is a script that says what
	// the test has it say, and passes every change until told otherwise.
	p.reviewer = filepath.Join(tmp, "claude")
	p.reviewSays("## What I read\n\nNothing is broken.\n\nVERDICT: PASS\n")
	if err := os.MkdirAll(filepath.Dir(p.remote), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := filepath.Join(tmp, "seed")
	p.dir = seed
	p.write("design/DESIGN.md", doc)
	p.write("app/main.txt", "one\ntwo\nthree\n")
	p.write("README.md", "# work\n")
	p.git("init", "-q", "-b", "main")
	p.git("add", "-A")
	p.git("commit", "-q", "-m", "feat: the first commit")
	p.exec(tmp, "git", "init", "-q", "--bare", "-b", "main", p.remote)
	p.git("push", "-q", p.remote, "main")
	p.dir = filepath.Join(tmp, "work")
	p.exec(tmp, "git", "clone", "-q", p.remote, p.dir)
	return p
}

func (p *project) write(name, body string) {
	p.t.Helper()
	f := filepath.Join(p.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte(body), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

// reviewSays sets what the session that reviews a change replies. It also
// leaves a mark each time it is started, so that a test can tell whether a
// session was run at all.
func (p *project) reviewSays(reply string) {
	p.t.Helper()
	said := p.reviewer + ".reply"
	if err := os.WriteFile(said, []byte(reply), 0o644); err != nil {
		p.t.Fatal(err)
	}
	// The same script stands in for the session that reads a changed design
	// cold. It tells the two apart by what it is asked, and answers the cold
	// read from a file of its own, which passes until a test says otherwise.
	cold := p.reviewer + ".cold"
	if _, err := os.Stat(cold); err != nil {
		if err := os.WriteFile(cold, []byte("It is clear.\n\nVERDICT: PASS\n"), 0o644); err != nil {
			p.t.Fatal(err)
		}
	}
	script := fmt.Sprintf("#!/bin/sh\nif grep -q 'This is the comprehension test'; then echo run >> %q; cat %q; else echo run >> %q; cat %q; fi\n", p.reviewer+".coldruns", cold, p.reviewer+".runs", said)
	if err := os.WriteFile(p.reviewer, []byte(script), 0o755); err != nil {
		p.t.Fatal(err)
	}
}

// coldSays sets what the session that reads a changed design cold replies.
func (p *project) coldSays(reply string) {
	p.t.Helper()
	if err := os.WriteFile(p.reviewer+".cold", []byte(reply), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

// coldreads is how many cold-read sessions have been started.
func (p *project) coldreads() int {
	b, _ := os.ReadFile(p.reviewer + ".coldruns")
	return strings.Count(string(b), "run")
}

// reviews is how many sessions have been started.
func (p *project) reviews() int {
	b, _ := os.ReadFile(p.reviewer + ".runs")
	return strings.Count(string(b), "run")
}

// env is the environment without the repository git handed this process: a
// test run from a hook must not act on the hook's repository.
func env(dir string) []string {
	var out []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") && !strings.HasPrefix(kv, "PWD=") {
			out = append(out, kv)
		}
	}
	return append(out, "PWD="+dir, "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
}

func (p *project) exec(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(append(env(dir), "HARNESS_CLAUDE="+p.reviewer), p.extra...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (p *project) git(args ...string) string {
	p.t.Helper()
	out, err := p.exec(p.dir, "git", args...)
	if err != nil {
		p.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(out)
}

// commit changes one line of the file and commits it.
func (p *project) commit(subject, body string) {
	p.t.Helper()
	p.write("app/main.txt", body)
	p.git("add", "-A")
	p.git("commit", "-q", "-m", subject)
}

// push runs the script, without a pull request: there is no server to open
// one on.
func (p *project) push() (string, error) {
	return p.exec(p.dir, "sh", p.script, "--no-pr")
}

// branches are the remote's, as "name name name".
func (p *project) branches() string {
	p.t.Helper()
	out, err := p.exec(p.remote, "git", "for-each-ref", "--format=%(refname:short)", "refs/heads")
	if err != nil {
		p.t.Fatal(err, out)
	}
	return strings.Join(strings.Fields(out), " ")
}

func (p *project) remoteMain() string {
	p.t.Helper()
	out, err := p.exec(p.remote, "git", "rev-parse", "main")
	if err != nil {
		p.t.Fatal(err, out)
	}
	return strings.TrimSpace(out)
}

// refused runs the script and requires that it refused, said why, and left
// the remote exactly as it was.
func (p *project) refused(why string) {
	p.t.Helper()
	before, main := p.branches(), p.remoteMain()
	out, err := p.push()
	if err == nil {
		p.t.Fatalf("the push was not refused:\n%s", out)
	}
	if !strings.Contains(out, why) {
		p.t.Errorf("the refusal does not say %q:\n%s", why, out)
	}
	if got := p.branches(); got != before || p.remoteMain() != main {
		p.t.Errorf("a refused push changed the remote: %q, was %q", got, before)
	}
}

// A change branch that passes is pushed, and main is not touched.
func TestAChangeBranchThatPassesIsPushed(t *testing.T) {
	p := newProject(t, "")
	main := p.remoteMain()
	p.git("checkout", "-q", "-b", "feat/a-fourth-line")
	p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
	out, err := p.push()
	if err != nil {
		t.Fatalf("the push failed: %v\n%s", err, out)
	}
	if got := p.branches(); got != "feat/a-fourth-line main" {
		t.Errorf("the remote has %q", got)
	}
	if p.remoteMain() != main {
		t.Error("main moved")
	}
}

// Nothing is ever pushed to main, nor a branch that is not named for a
// change: work found on one is moved to a branch named for it, and that is
// what is pushed. The name is the first commit's subject, whole.
func TestWorkOnMainOrAStrayBranchIsMovedAndMainIsNeverPushed(t *testing.T) {
	cases := []struct{ name, from, subject, want string }{
		{"on main", "main", "fix(app): mend the third line", "fix/mend-the-third-line"},
		{"on a branch someone else named", "claude/session-123", "Add a fourth line", "feat/add-a-fourth-line"},
		{"a long subject is cut at a word", "main", "feat: a subject that goes on for rather longer than a branch name should", "feat/a-subject-that-goes-on-for-rather-longer"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := newProject(t, "")
			main := p.remoteMain()
			if c.from != "main" {
				p.git("checkout", "-q", "-b", c.from)
			}
			p.commit(c.subject, "one\ntwo\nthree\nfour\n")
			out, err := p.push()
			if err != nil {
				t.Fatalf("the push failed: %v\n%s", err, out)
			}
			if got := p.branches(); got != c.want+" main" {
				t.Errorf("the remote has %q, want %q beside main\n%s", got, c.want, out)
			}
			if p.remoteMain() != main {
				t.Error("main moved")
			}
			if got := p.git("rev-parse", "--abbrev-ref", "HEAD"); got != c.want {
				t.Errorf("left on %q", got)
			}
		})
	}
}

// A branch whose pull request has landed is not pushed to again: new work on
// it is moved to a branch of its own.
func TestABranchAlreadyMergedIsNotPushedToAgain(t *testing.T) {
	p := newProject(t, "")
	p.git("checkout", "-q", "-b", "feat/a-fourth-line")
	p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
	if out, err := p.push(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	// It merges, on the server.
	if out, err := p.exec(p.remote, "git", "update-ref", "refs/heads/main", "refs/heads/feat/a-fourth-line"); err != nil {
		t.Fatal(err, out)
	}
	merged := p.git("rev-parse", "HEAD")
	p.commit("feat: a fifth line", "one\ntwo\nthree\nfour\nfive\n")
	out, err := p.push()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "already been merged") {
		t.Errorf("the script did not say the branch had merged:\n%s", out)
	}
	if got := p.branches(); got != "feat/a-fifth-line feat/a-fourth-line main" {
		t.Errorf("the remote has %q", got)
	}
	if got, _ := p.exec(p.remote, "git", "rev-parse", "feat/a-fourth-line"); strings.TrimSpace(got) != merged {
		t.Error("the merged branch was pushed to")
	}
}

// What is pushed is what was validated: a tree with uncommitted work is
// refused.
func TestADirtyTreeIsRefused(t *testing.T) {
	p := newProject(t, "")
	p.git("checkout", "-q", "-b", "feat/a-fourth-line")
	p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
	p.write("app/main.txt", "one\ntwo\nthree\nfour\nand not committed\n")
	p.refused("Working tree is dirty")
}

// A branch that will not merge is refused here, with the file named, and not
// minutes later on the server.
func TestABranchThatDoesNotMergeCleanlyIsRefused(t *testing.T) {
	p := newProject(t, "")
	p.git("checkout", "-q", "-b", "feat/mine")
	p.commit("feat: mine", "one\nMINE\nthree\n")
	// Someone else's change to the same line lands on main first.
	other := filepath.Join(filepath.Dir(p.dir), "other")
	if out, err := p.exec(filepath.Dir(p.dir), "git", "clone", "-q", p.remote, other); err != nil {
		t.Fatal(err, out)
	}
	if err := os.WriteFile(filepath.Join(other, "app", "main.txt"), []byte("one\nTHEIRS\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"commit", "-q", "-am", "feat: theirs"}, {"push", "-q", "origin", "main"}} {
		if out, err := p.exec(other, "git", args...); err != nil {
			t.Fatal(err, out)
		}
	}
	before, main := p.branches(), p.remoteMain()
	out, err := p.push()
	if err == nil || !strings.Contains(out, "does not merge cleanly") || !strings.Contains(out, "app/main.txt") {
		t.Fatalf("a conflict was not refused with its file named (%v):\n%s", err, out)
	}
	if p.branches() != before || p.remoteMain() != main {
		t.Error("a refused push changed the remote")
	}
}

// A branch the checker refuses is not pushed.
func TestABranchTheCheckerRefusesIsNotPushed(t *testing.T) {
	p := newProject(t, "")
	p.git("checkout", "-q", "-b", "feat/a-stray-file")
	p.write("stray/file.txt", "under no glob the design lists\n")
	p.git("add", "-A")
	p.git("commit", "-q", "-m", "feat: a stray file")
	p.refused("The checker failed. Nothing pushed.")
}

// Where the design asks for Conventional Commits, a branch whose first
// commit would give the pull request a title that is not one is refused; in
// a repository that has not asked, the same subject is pushed.
func TestATitleThatIsNotConventionalIsRefusedWhereTheDesignAsks(t *testing.T) {
	p := newProject(t, "commits: conventional\n")
	p.git("checkout", "-q", "-b", "feat/a-fourth-line", "--no-track", "origin/main")
	p.write("app/main.txt", "one\ntwo\nthree\nfour\n")
	p.git("add", "-A")
	p.git("commit", "-q", "--no-verify", "-m", "Added a fourth line")
	p.refused("is not a Conventional Commit")

	q := newProject(t, "")
	q.git("checkout", "-q", "-b", "feat/a-fourth-line")
	q.commit("Added a fourth line", "one\ntwo\nthree\nfour\n")
	if out, err := q.push(); err != nil {
		t.Fatalf("a repository that has not asked for the convention was held to it: %v\n%s", err, out)
	}
}

// fakeGH puts a gh on the project's PATH that answers the three reads
// cmd/protection makes: the repository, the branch's protection as given
// (empty is a branch with none), and no rulesets.
func (p *project) fakeGH(protection string) {
	p.t.Helper()
	bin := filepath.Join(filepath.Dir(p.dir), "bin")
	reply := filepath.Join(bin, "protection.json")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(reply, []byte(protection), 0o644); err != nil {
		p.t.Fatal(err)
	}
	script := fmt.Sprintf(`#!/bin/sh
for a in "$@"; do path="$a"; done
case "$path" in
  repos/acme/work) echo '{}' ;;
  repos/acme/work/branches/main/protection)
    if [ -s %[1]q ]; then cat %[1]q; else
      echo '{"message":"Branch not protected"}'; echo 'gh: Branch not protected (HTTP 404)' >&2; exit 1
    fi ;;
  repos/acme/work/rules/branches/main) echo '[]' ;;
  *) echo "gh: Not Found (HTTP 404)" >&2; exit 1 ;;
esac
`, reply)
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		p.t.Fatal(err)
	}
	p.extra = []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH")}
}

// Where the design asks for it, a push is refused while the server's
// protection of main lacks something, and says what; with all of it there
// the push goes through; and a repository that has not asked has nothing
// read, whatever the server holds.
func TestAPushIsRefusedWhileTheServersProtectionLacksSomething(t *testing.T) {
	const there = `{"required_status_checks": {"contexts": ["harness"]}, "required_pull_request_reviews": {}, "allow_force_pushes": {"enabled": false}}`

	p := newProjectAt(t, "protection: required\n", "github.com/acme/work.git")
	p.git("checkout", "-q", "-b", "feat/a-fourth-line")
	p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
	p.fakeGH("")
	p.refused("a pull request is not required")
	p.fakeGH(`{"required_pull_request_reviews": {}, "allow_force_pushes": {"enabled": false}}`)
	p.refused("the `harness` status check is not required")
	p.fakeGH(there)
	if out, err := p.push(); err != nil || !strings.Contains(p.branches(), "feat/a-fourth-line") {
		t.Fatalf("a push to a protected repository was refused: %v\n%s", err, out)
	}

	q := newProjectAt(t, "", "github.com/acme/work.git")
	q.git("checkout", "-q", "-b", "feat/a-fourth-line")
	q.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
	q.fakeGH("")
	if out, err := q.push(); err != nil || strings.Contains(out, "protection") {
		t.Fatalf("a repository that has not asked had its protection read: %v\n%s", err, out)
	}
}

// Where the design's frontmatter says how a change branch is named, a branch
// named so is pushed as it is, and feat/ is no longer one. Work that must
// move goes to a name the script can build that matches; where the pattern
// asks for something it cannot know, a ticket number, it refuses, says what
// name is needed, and moves and pushes nothing.
func TestABranchIsNamedAsTheDesignAsksAndStrayWorkIsMovedOnlyToSuchAName(t *testing.T) {
	const tickets = "branches: '[A-Z]+-[0-9]+/.+'\n"

	t.Run("a branch named as the design asks is pushed", func(t *testing.T) {
		p := newProject(t, tickets)
		p.git("checkout", "-q", "-b", "SHOP-12/a-fourth-line")
		p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
		if out, err := p.push(); err != nil {
			t.Fatalf("the push failed: %v\n%s", err, out)
		}
		if got := p.branches(); got != "SHOP-12/a-fourth-line main" {
			t.Errorf("the remote has %q", got)
		}
	})

	t.Run("no name can be built, so nothing is moved", func(t *testing.T) {
		for _, from := range []string{"main", "feat/a-fourth-line"} {
			p := newProject(t, tickets)
			if from != "main" {
				p.git("checkout", "-q", "-b", from)
			}
			p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
			tip := p.git("rev-parse", "HEAD")
			p.refused("safe-push cannot name a branch for this work")
			out, _ := p.push()
			for _, want := range []string{"[A-Z]+-[0-9]+/.+", "design/DESIGN.md, branches:", "git switch -c"} {
				if !strings.Contains(out, want) {
					t.Errorf("from %s, the refusal does not say %q:\n%s", from, want, out)
				}
			}
			if got := p.git("rev-parse", "--abbrev-ref", "HEAD"); got != from || p.git("rev-parse", "HEAD") != tip {
				t.Errorf("from %s, the work was moved: on %q", from, got)
			}
			if got := p.git("branch", "--format=%(refname:short)"); strings.Contains(got, "a-fourth-line") && from == "main" {
				t.Errorf("a branch was made that could not be pushed: %q", got)
			}
		}
	})

	t.Run("a name that matches is built where one can be", func(t *testing.T) {
		cases := []struct{ pattern, want string }{
			{"(feat|fix|chore)/[a-z0-9-]+", "feat/a-fourth-line"},
			{"[a-z0-9-]+", "a-fourth-line"},
		}
		for _, c := range cases {
			p := newProject(t, "branches: '"+c.pattern+"'\n")
			main := p.remoteMain()
			p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
			out, err := p.push()
			if err != nil {
				t.Fatalf("%s: the push failed: %v\n%s", c.pattern, err, out)
			}
			if got := p.branches(); got != c.want+" main" || p.remoteMain() != main {
				t.Errorf("%s: the remote has %q, want %q beside main\n%s", c.pattern, got, c.want, out)
			}
		}
	})

	t.Run("a pattern that is not one pushes nothing", func(t *testing.T) {
		p := newProject(t, "branches: '(feat'\n")
		p.git("checkout", "-q", "-b", "feat/a-fourth-line")
		p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
		p.refused("is not a regular expression")
	})
}

// ruled is a design that states one rule no pattern could check.
const ruled = "---\nfiles:\n  - app/**\n%s---\n\n# work\n\n## Scope\n\nA thing to push.\n\n## What must always hold\n\n- **INV-001** — The file never holds the word four. *(read at review)*\n"

// A change the review finds to break a rule the design states is not pushed;
// where the design says the review is advice it is said and pushed; where it
// says off no session is started. Nothing the author of the change writes
// lets the finding stand.
func TestAChangeTheReviewRefusesIsNotPushed(t *testing.T) {
	breach := "## What I read\n\nINV-001.\n\nBREACH INV-001 app/main.txt:4 — the line adds the word four, which the rule forbids.\n\nVERDICT: FAIL\n"
	start := func(frontmatter string) *project {
		p := newProjectOf(t, fmt.Sprintf(ruled, frontmatter), "remote.git")
		p.git("checkout", "-q", "-b", "feat/a-fourth-line")
		p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
		p.reviewSays(breach)
		return p
	}

	p := start("")
	p.refused("The review refused the change")
	if p.reviews() != 1 {
		t.Fatalf("the change was reviewed %d times, want once", p.reviews())
	}

	// Said to be overruled, in a commit message and in a note: it is refused
	// all the same, since the author of a change does not excuse it.
	p.write("design/changes/2026-01-01-four.md", "# Four\n\n## Overruled\n\n- INV-001 app/main.txt: the word is in a quotation.\n")
	p.git("add", "-A")
	p.git("commit", "-q", "-m", "docs: why\n\nOverruled:\n- INV-001 app/main.txt: the word is in a quotation.\n")
	p.refused("The review refused the change")

	p = start("review: advice\n")
	if out, err := p.push(); err != nil || !strings.Contains(out, "FAIL  INV-001") {
		t.Fatalf("advice refused the push, or did not say the breach: %v\n%s", err, out)
	}

	// Switched off, a rule only a reader could hold is held by nothing, and
	// the checker refuses that before any session could start.
	p = start("review: off\n")
	p.refused("INV-001 is held by nothing")

	// Switched off where every rule has a check, no session is started.
	p = start("review: off\nrules:\n  - id: INV-001\n    forbid: 'five'\n")
	if out, err := p.push(); err != nil || p.reviews() != 0 {
		t.Fatalf("with review off: %v, %d session(s) started\n%s", err, p.reviews(), out)
	}

	// A rule the design does not define, or a file the change does not
	// touch, is the session citing what is not there: it refuses nothing.
	p = start("")
	p.reviewSays("BREACH INV-099 app/main.txt:4 — no such rule.\nBREACH INV-001 app/other.txt:1 — not in this change.\n\nVERDICT: FAIL\n")
	if out, err := p.push(); err != nil || strings.Count(out, "cited what it was not given") != 2 {
		t.Fatalf("an unanchored finding refused the push, or was not said: %v\n%s", err, out)
	}

	// A session that does not end in a verdict reviewed nothing, and a
	// change that was not reviewed is not pushed.
	p = start("")
	p.reviewSays("I could not finish.\n")
	p.refused("could not be reviewed")
}

// The review is not gone around by leaving the code alone, by asking again,
// or by putting something in the claude tool's place without it being said.
// A change to the design alone is reviewed, and one that weakens a rule
// without its note naming the rule is not pushed. Code refused and then
// passed with no line changed says so. A session that is not the claude tool
// is said not to be.
func TestTheReviewIsNotGoneAround(t *testing.T) {
	p := newProject(t, "")
	p.git("checkout", "-q", "-b", "feat/a-rule")
	p.write("design/DESIGN.md", fmt.Sprintf(ruled, ""))
	p.git("add", "-A")
	p.git("commit", "-q", "-m", "design: a rule")
	out, err := p.push()
	if err != nil || p.reviews() != 1 {
		t.Fatalf("a change to the design alone: %v, reviewed %d time(s), want once\n%s", err, p.reviews(), out)
	}
	if !strings.Contains(out, "not the claude tool") {
		t.Fatalf("a session run by something else was not said to be:\n%s", out)
	}
	// No pull request is opened here, so the review is kept for whoever opens it.
	kept, err := os.ReadFile(filepath.Join(p.dir, ".git", "harness-review.md"))
	if err != nil || !strings.Contains(string(kept), "<!-- design-review head=") || !strings.Contains(out, "harness-review.md") {
		t.Fatalf("the review of a push with no pull request was not kept, or not named: %v\n%s", err, out)
	}

	// A rule loosened is a proposal: it refuses nothing, and it is put first
	// for the person who approves the design.
	p = newProjectOf(t, fmt.Sprintf(ruled, ""), "remote.git")
	p.git("checkout", "-q", "-b", "feat/loosen-it")
	p.write("design/DESIGN.md", strings.Replace(fmt.Sprintf(ruled, ""), "never holds the word four", "seldom holds the word four", 1))
	p.git("add", "-A")
	p.git("commit", "-q", "-m", "design: loosen it")
	p.reviewSays("WEAKENED INV-001 design/DESIGN.md:14 — never has become seldom.\n\nVERDICT: FAIL\n")
	if out, err := p.push(); err != nil || !strings.Contains(out, "the change weakens INV-001, which a person reviews") {
		t.Fatalf("a rule weakened refused the push, or was not said: %v\n%s", err, out)
	}
	kept, _ = os.ReadFile(filepath.Join(p.dir, ".git", "harness-review.md"))
	if !strings.Contains(string(kept), "This change proposes to weaken 1 rule(s) of the design. A person must review that before it is merged.") {
		t.Fatalf("the pull request does not put the weakened rule first:\n%s", kept)
	}

	// The rule loosened beside the code that needed it loosened is not
	// pushed at all: a change is the design's or the code's.
	p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
	p.refused("alters the design (design/DESIGN.md) and code the design accounts for (app/main.txt)")

	// Code refused, asked again with not a line changed, and passed: said so.
	p = newProjectOf(t, fmt.Sprintf(ruled, ""), "remote.git")
	p.git("checkout", "-q", "-b", "feat/a-fourth-line")
	p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")
	p.reviewSays("BREACH INV-001 app/main.txt:4 — the line adds the word four.\n\nVERDICT: FAIL\n")
	p.refused("The review refused the change")
	p.reviewSays("## What I read\n\nNothing is broken.\n\nVERDICT: PASS\n")
	if out, err := p.push(); err != nil || !strings.Contains(out, "refused 1 time(s) before, and passes now with no line changed") {
		t.Fatalf("code refused and then passed unchanged did not say so: %v\n%s", err, out)
	}
}

// A design nobody can follow is not merged. A change that alters the design
// has the altered document read by a session with no memory, and one it
// cannot explain is not pushed. A change that leaves the design alone starts
// no such session; where the design says the cold read is advice it is said
// and pushed, and where it says off none is started. A text that passed is
// not paid for twice, and one that passes after being refused says so.
func TestAnUnclearDesignIsNotPushed(t *testing.T) {
	const unclear = "I cannot say what the reconciler is.\n\nVERDICT: FAIL\n"
	start := func(frontmatter string) *project {
		p := newProject(t, "")
		p.git("checkout", "-q", "-b", "feat/a-rule")
		p.write("design/DESIGN.md", fmt.Sprintf(ruled, frontmatter))
		p.git("add", "-A")
		p.git("commit", "-q", "-m", "design: a rule")
		return p
	}

	p := start("")
	p.coldSays(unclear)
	p.refused("could not explain the repository from a design document this change alters")
	if p.coldreads() != 1 || p.reviews() != 0 {
		t.Fatalf("an unclear design: %d cold read(s) and %d review(s), want one and none", p.coldreads(), p.reviews())
	}
	kept, _ := os.ReadFile(filepath.Join(p.dir, ".git", "harness-coldread.md"))
	if !strings.Contains(string(kept), "design/DESIGN.md: FAIL") || !strings.Contains(string(kept), "the reconciler") {
		t.Fatalf("what the cold read found was not kept for the author:\n%s", kept)
	}

	// Asked again with not a word changed, and this time it passes: said so.
	p.coldSays("It is clear.\n\nVERDICT: PASS\n")
	out, err := p.push()
	if err != nil || !strings.Contains(out, "this same text was refused 1 time(s) before it passed") {
		t.Fatalf("a design refused and then passed unchanged did not say so: %v\n%s", err, out)
	}
	if !strings.Contains(out, "not the claude tool") {
		t.Fatalf("a cold read run by something else was not said to be:\n%s", out)
	}
	kept, _ = os.ReadFile(filepath.Join(p.dir, ".git", "harness-review.md"))
	if !strings.Contains(string(kept), "Cold read of the changed design") || !strings.Contains(string(kept), "passed after this same text was refused 1 time(s)") {
		t.Fatalf("the cold read is not with the review, for the pull request:\n%s", kept)
	}

	// The same text, pushed again: it passed, and it is not asked again.
	before := p.coldreads()
	p.write("README.md", "# work, described\n")
	p.git("add", "-A")
	p.git("commit", "-q", "-m", "docs: the readme")
	if out, err := p.push(); err != nil || p.coldreads() != before || !strings.Contains(out, "not asked again") {
		t.Fatalf("a text that passed was asked about again: %v, %d session(s) more\n%s", err, p.coldreads()-before, out)
	}

	// A change that leaves the design alone starts no cold read.
	p = newProject(t, "")
	p.git("checkout", "-q", "-b", "feat/a-line")
	p.write("app/main.txt", "one\ntwo\nthree\nfive\n")
	p.git("add", "-A")
	p.git("commit", "-q", "-m", "feat: a fifth line")
	p.coldSays(unclear)
	if out, err := p.push(); err != nil || p.coldreads() != 0 {
		t.Fatalf("a change to code alone: %v, %d cold read(s), want none\n%s", err, p.coldreads(), out)
	}

	p = start("coldread: advice\n")
	p.coldSays(unclear)
	if out, err := p.push(); err != nil || !strings.Contains(out, "coldread: advice, so nothing is refused") {
		t.Fatalf("with the cold read as advice: %v\n%s", err, out)
	}

	p = start("coldread: off\n")
	p.coldSays(unclear)
	if out, err := p.push(); err != nil || p.coldreads() != 0 {
		t.Fatalf("with the cold read off: %v, %d session(s) started\n%s", err, p.coldreads(), out)
	}

	// A session that gives no verdict read nothing clearly, and it refuses.
	p = start("")
	p.coldSays("I could not finish.\n")
	p.refused("could not explain the repository")
}

// The checker runs at every commit: the hook refuses one the checker refuses,
// without running the repository's own gate, and passes one it does not.
func TestACommitTheCheckerRefusesIsNotMade(t *testing.T) {
	p := newProject(t, "validate: 'false'\n")
	hook, err := filepath.Abs(filepath.Join("hooks", "pre-commit"))
	if err != nil {
		t.Fatal(err)
	}
	p.git("checkout", "-q", "-b", "feat/a-line")
	p.write("app/main.txt", "one\ntwo\nthree\nfive\n")
	// The gate would fail, and the hook does not run it.
	if out, err := p.exec(p.dir, "sh", hook); err != nil {
		t.Fatalf("a commit the checker passes was refused: %v\n%s", err, out)
	}
	p.write("lib/new.txt", "a file the design does not account for\n")
	out, err := p.exec(p.dir, "sh", hook)
	if err == nil || !strings.Contains(out, "lib/new.txt") {
		t.Fatalf("a commit the checker refuses was let through: %v\n%s", err, out)
	}
}

// A change is held to the branch it is headed for. Where the design protects
// a release line, a fix for it is compared, reviewed and judged against that
// line, not the default branch; a branch that is neither is refused; and no
// change is made on a protected branch itself.
func TestAChangeHeadedForAProtectedBranchIsHeldToThatBranch(t *testing.T) {
	p := newProject(t, "protected: ['release/*']\n")
	// A release line with a commit the default branch does not have.
	p.git("checkout", "-q", "-b", "release/1")
	p.commit("fix: only on the release line", "one\ntwo\nthree\nr1\n")
	p.git("push", "-q", "origin", "release/1")
	p.git("checkout", "-q", "-b", "fix/hot")
	p.commit("fix: a hot fix", "one\ntwo\nthree\nr1\nhot\n")

	// Headed for the default branch, it is read as both commits.
	out, err := p.exec(p.dir, "sh", p.script, "--no-pr", "--into", "release/1")
	if err != nil || !strings.Contains(out, "1 commit(s) ahead of release/1") || !strings.Contains(out, "merges cleanly into origin/release/1") {
		t.Fatalf("a fix headed for the release line was not judged against it: %v\n%s", err, out)
	}
	if strings.Contains(out, "only on the release line") {
		t.Fatalf("the release line's own commit was read as part of the change:\n%s", out)
	}

	// A branch the design does not protect is not somewhere a change is headed.
	p.git("checkout", "-q", "-b", "fix/another")
	p.commit("fix: another", "one\ntwo\nthree\nr1\nhot\nmore\n")
	out, err = p.exec(p.dir, "sh", p.script, "--no-pr", "--into", "fix/hot")
	if err == nil || !strings.Contains(out, "fix/hot is neither the default branch nor one the design protects") {
		t.Fatalf("a change headed for an unprotected branch was pushed: %v\n%s", err, out)
	}

	// A protected branch is never a change branch, whatever its name.
	harness := filepath.Dir(p.script)
	if out, err := p.exec(p.dir, "go", "-C", harness, "run", "./cmd/branch", "-root", p.dir, "release/1"); err == nil || !strings.Contains(out, "a branch the design protects") {
		t.Fatalf("a protected branch was taken for a change branch: %v\n%s", err, out)
	}
	if out, err := p.exec(p.dir, "go", "-C", harness, "run", "./cmd/branch", "-root", p.dir, "fix/hot"); err != nil {
		t.Fatalf("a change branch was refused: %v\n%s", err, out)
	}
}

// Nothing is pushed straight to the default branch or to a branch the design
// protects: the hook refuses it however the push is issued, and lets a change
// branch through to the checker.
func TestAProtectedBranchIsNeverPushedTo(t *testing.T) {
	p := newProject(t, "protected: ['release/*']\n")
	hook, err := filepath.Abs(filepath.Join("hooks", "pre-push"))
	if err != nil {
		t.Fatal(err)
	}
	push := func(ref string) (string, error) {
		cmd := exec.Command("sh", hook, "origin", p.remote)
		cmd.Dir = p.dir
		cmd.Env = env(p.dir)
		cmd.Stdin = strings.NewReader("refs/heads/x 1111111111111111111111111111111111111111 " + ref + " 0000000000000000000000000000000000000000\n")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	for _, ref := range []string{"refs/heads/main", "refs/heads/release/2"} {
		if out, err := push(ref); err == nil || !strings.Contains(out, "refusing to push to "+strings.TrimPrefix(ref, "refs/heads/")) {
			t.Fatalf("a push to %s was let through: %v\n%s", ref, err, out)
		}
	}
	if out, err := push("refs/heads/feat/a-line"); err != nil {
		t.Fatalf("a push to a change branch was refused: %v\n%s", err, out)
	}
}

// A check is a push that sends nothing: every step that can refuse runs on
// what a push would send, a change that would be refused is refused, one that
// would pass is said to, and the remote is as it was. Work on a branch that
// is not a change branch is checked where it stands and not moved.
func TestACheckRunsEverythingAndPushesNothing(t *testing.T) {
	p := newProjectOf(t, fmt.Sprintf(ruled, ""), "remote.git")
	before := p.branches()
	p.git("checkout", "-q", "-b", "feat/a-fourth-line")
	p.commit("feat: a fourth line", "one\ntwo\nthree\nfour\n")

	p.reviewSays("BREACH INV-001 app/main.txt:4 — the line adds the word four.\n\nVERDICT: FAIL\n")
	out, err := p.exec(p.dir, "sh", p.script, "--check", "--no-pr")
	if err == nil || !strings.Contains(out, "The review refused the change") {
		t.Fatalf("a check passed a change a push would refuse: %v\n%s", err, out)
	}

	p.reviewSays("## What I read\n\nNothing is broken.\n\nVERDICT: PASS\n")
	out, err = p.exec(p.dir, "sh", p.script, "--check", "--no-pr")
	if err != nil || !strings.Contains(out, "Nothing was pushed and nothing was opened") || p.reviews() != 2 {
		t.Fatalf("a check of a change that passes: %v, %d review(s)\n%s", err, p.reviews(), out)
	}
	if got := p.branches(); got != before {
		t.Fatalf("a check pushed something: the remote had %q and has %q", before, got)
	}

	// On a branch that is not a change branch, nothing is moved.
	p.git("checkout", "-q", "-b", "scratch")
	out, err = p.exec(p.dir, "sh", p.script, "--check", "--no-pr")
	if err != nil || !strings.Contains(out, "A push would move this work to a change branch") || strings.TrimSpace(p.git("branch", "--show-current")) != "scratch" {
		t.Fatalf("a check moved work, or did not say a push would: %v\n%s", err, out)
	}
}
