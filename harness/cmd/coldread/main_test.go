package main

import (
	"errors"
	"harness/internal/design"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"harness/internal/session"
	"testing"
)

// The script judges nothing itself: a session's reply is a pass
// only when it ends in the verdict form, one failure fails the run, and a
// session is handed its prompt, the design and, for readiness, the change —
// and nothing else. The model is faked; what these pin is the script.

func TestAVerdictIsReadFromTheLastLineAndNothingElseCounts(t *testing.T) {
	cases := []struct {
		reply       string
		pass, found bool
	}{
		{"Reasons.\n\nVERDICT: PASS\n", true, true},
		{"Reasons.\n\nVERDICT: FAIL", false, true},
		{"verdict: pass", false, false},                // the prefix is exact
		{"VERDICT: pass", true, true},                  // the word is not
		{"VERDICT: PASS\n\nMore after.", false, false}, // not the last line
		{"VERDICT: MAYBE", false, false},
		{"", false, false},
		{"I think it passes.", false, false},
	}
	for _, c := range cases {
		pass, found := parseVerdict(c.reply, "VERDICT:")
		if pass != c.pass || found != c.found {
			t.Errorf("%q: got pass=%v found=%v, want pass=%v found=%v", c.reply, pass, found, c.pass, c.found)
		}
	}
}

func fakeRunner(replies map[string]string, err error, seen *[]string) session.Runner {
	return func(model, prompt string) (string, error) {
		*seen = append(*seen, prompt)
		if err != nil {
			return "", err
		}
		for key, reply := range replies {
			if strings.HasPrefix(prompt, key) {
				return reply, nil
			}
		}
		return "", errors.New("no canned reply")
	}
}

var both = []test{
	{Name: "comprehension", Prompt: "COMPREHENSION PROMPT\n\n---\n"},
	{Name: "readiness", Prompt: "READINESS PROMPT\n\n---\n"},
}

func TestASessionIsHandedItsPromptTheDesignAndNothingElse(t *testing.T) {
	var seen []string
	r := fakeRunner(map[string]string{"COMPREHENSION": "ok\nVERDICT: PASS", "READINESS": "ok\nVERDICT: PASS"}, nil, &seen)
	head := "# x\n\nTHE DESIGN\n"
	change := "The change.\n"
	vs := run(both, head, change, session.Settings{Model: "m", Verdict: "VERDICT:"}, r)
	if len(seen) != 2 {
		t.Fatalf("expected two sessions, got %d", len(seen))
	}
	want := []string{
		"COMPREHENSION PROMPT\n\n---\n\n# x\n\nTHE DESIGN\n",
		"READINESS PROMPT\n\n---\n\n# x\n\nTHE DESIGN\n\n---\n\nThe change.\n",
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("session %d was handed:\n%q\nwant:\n%q", i, seen[i], want[i])
		}
	}
	for _, v := range vs {
		if !v.Pass || v.Err != nil {
			t.Errorf("%s: expected a pass, got %+v", v.Test, v)
		}
		if v.Model != "m" {
			t.Errorf("%s: the model is recorded with the verdict, got %q", v.Test, v.Model)
		}
	}
}

func TestOneFailureFailsTheRunAndIsReportedWithItsReasons(t *testing.T) {
	var seen []string
	r := fakeRunner(map[string]string{
		"COMPREHENSION": "fine\nVERDICT: PASS",
		"READINESS":     "The weight is pinned in ADR-0014 §3.\nVERDICT: FAIL",
	}, nil, &seen)
	vs := run(both, "head", "change", session.Settings{Model: "m", Verdict: "VERDICT:"}, r)
	failed := 0
	for _, v := range vs {
		if !v.Pass {
			failed++
			if v.Test != "readiness" || !strings.Contains(v.Reply, "pinned in ADR-0014") {
				t.Errorf("the failure is not the readiness session's with its reasons: %+v", v)
			}
		}
	}
	if failed != 1 {
		t.Fatalf("expected exactly one failure, got %d", failed)
	}
	md := markdown("x", []string{"design/DESIGN.md"}, vs)
	for _, want := range []string{"readiness: FAIL", "pinned in ADR-0014", "comprehension: PASS", "model m"} {
		if !strings.Contains(md, want) {
			t.Errorf("the markdown for the pull request does not say %q:\n%s", want, md)
		}
	}
}

func TestAReplyWithNoVerdictLineIsAFailureNotAPass(t *testing.T) {
	var seen []string
	r := fakeRunner(map[string]string{"COMPREHENSION": "I think this is fine."}, nil, &seen)
	vs := run(both[:1], "head", "change", session.Settings{Model: "m", Verdict: "VERDICT:"}, r)
	if vs[0].Pass || vs[0].Err == nil || !strings.Contains(vs[0].Err.Error(), "nothing else counts") {
		t.Fatalf("expected a failure for want of a verdict line, got %+v", vs[0])
	}
}

func TestASessionThatCannotRunIsAFailure(t *testing.T) {
	var seen []string
	r := fakeRunner(nil, errors.New("claude: not found"), &seen)
	vs := run(both[:1], "head", "change", session.Settings{Model: "m", Verdict: "VERDICT:"}, r)
	if vs[0].Pass || vs[0].Err == nil {
		t.Fatalf("expected a failure, got %+v", vs[0])
	}
	if !strings.Contains(headline(vs[0]), "not found") {
		t.Fatalf("the reason is not reported: %s", headline(vs[0]))
	}
}

// Asked about one area, a session is handed the design and that area's
// spine, and no other area's; an area the design does not define is an
// error, not a read of the design alone.
func TestAnAreaIsReadWithTheDesignAndWithoutTheOtherAreas(t *testing.T) {
	repo := &design.Repo{Spines: []design.Spine{
		{Name: "cart", Path: "design/spines/cart.md", Doc: "---\ntests: []\n---\n# cart\n\nCART RULES\n"},
		{Name: "checkout", Path: "design/spines/checkout.md", Doc: "CHECKOUT RULES"},
	}}
	head, reading, err := handed(repo, "# shop\n\nTHE DESIGN\n", "cart")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(head, "THE DESIGN") || !strings.Contains(head, "CART RULES") || strings.Contains(head, "CHECKOUT RULES") {
		t.Fatalf("handed the wrong documents:\n%s", head)
	}
	if strings.Index(head, "THE DESIGN") > strings.Index(head, "CART RULES") {
		t.Fatal("the design is read before the spine")
	}
	if len(reading) != 2 || reading[1] != "design/spines/cart.md" {
		t.Fatalf("reading %v", reading)
	}
	if _, _, err := handed(repo, "x", "returns"); err == nil {
		t.Fatal("an area the design does not define was read")
	}
	if head, reading, _ := handed(repo, "x", ""); head != "x" || len(reading) != 1 {
		t.Fatal("with no area named, the design alone is handed over")
	}
}

const aDesign = "---\nfiles: [app/**]\n---\n\n# shop\n\n## Scope\n\nA shop.\n\n## What must always hold\n\n- **INV-001** — a cart is never negative.\n\n## Decisions\n\n### ADR-0001 — one cart a session\n\nNot recorded. TODO(design)\n\n## The files\n\n`app/` is the shop.\n"

// A document that is not a design is known for one from the document alone:
// a skeleton by the line it carries, frontmatter that accounts for no file,
// a document without the sections that hold what governs, and, asked about
// one area, a spine that is still a skeleton. A draft with marks still in it
// is a design, and so is one that only speaks of the skeleton's mark.
func TestADocumentThatIsNotADesignIsKnownWithoutAskingASession(t *testing.T) {
	files := design.Design{Files: []string{"app/**"}}
	areas := design.Design{Spines: []design.Area{{Name: "cart", Files: []string{"app/cart/**"}}}}
	skeleton := strings.Replace(aDesign, "# shop\n", "# shop\n\n"+design.SkeletonMark+"\n", 1)
	cases := []struct {
		name  string
		repo  *design.Repo
		main  string
		spine string
		why   string // "" when it is a design
		first string
	}{
		{name: "a design, with a mark left in it", repo: &design.Repo{Design: files}, main: aDesign},
		{name: "a design that speaks of the mark", repo: &design.Repo{Design: files}, main: aDesign + "\nA skeleton carries `" + design.SkeletonMark + "`.\n"},
		{name: "a design whose files are all in areas", repo: &design.Repo{Design: areas}, main: aDesign},
		{name: "a skeleton", repo: &design.Repo{Design: files}, main: skeleton,
			why: "design/DESIGN.md is still a skeleton", first: "go -C ../harness run ./cmd/reverse draft  and answer each TODO(design)"},
		{name: "no files", repo: &design.Repo{}, main: aDesign,
			why: "accounts for no files", first: "under files:"},
		{name: "a README under frontmatter", repo: &design.Repo{Design: files}, main: "---\nfiles: [app/**]\n---\n\n# shop\n\n## Install\n\nRun make.\n\n```\n## Decisions\n```\n",
			why: `has no section "What must always hold", "Decisions", "Files"`, first: "../harness/templates/DESIGN.md"},
		{name: "one section missing", repo: &design.Repo{Design: files}, main: strings.Replace(aDesign, "## Decisions", "## Choices", 1),
			why: `has no section "Decisions", so`, first: "write them"},
		{name: "an area whose spine is a skeleton", spine: "cart", main: aDesign,
			repo: &design.Repo{Design: areas, Spines: []design.Spine{{Name: "cart", Path: "design/spines/cart.md", Doc: "# cart\n\n" + design.SkeletonMark + "\n"}}},
			why:  "design/spines/cart.md is still a skeleton", first: "run ./cmd/reverse draft -spine cart"},
		{name: "an area whose spine is drafted", spine: "cart", main: aDesign,
			repo: &design.Repo{Design: areas, Spines: []design.Spine{{Name: "cart", Path: "design/spines/cart.md", Doc: "# cart\n\nCART RULES\n"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			why, first := notADesign(c.repo, c.main, c.spine, "../harness")
			if c.why == "" {
				if why != "" {
					t.Fatalf("a design was refused: %s", why)
				}
				return
			}
			if !strings.Contains(why, c.why) {
				t.Errorf("why is %q, want it to hold %q", why, c.why)
			}
			if !strings.Contains(first, c.first) {
				t.Errorf("what to do first is %q, want it to hold %q", first, c.first)
			}
		})
	}
}

// The command itself, run on a skeleton, starts no session: it refuses,
// says there is no design to test and what to do first, and the stand-in for
// the claude tool is never run. Run on a design, the same stand-in is run,
// which is what shows the first case would have started one.
func TestADocumentThatIsNotADesignIsRefusedBeforeAnySessionIsStarted(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh to stand in for the claude tool")
	}
	skeleton := strings.Replace(aDesign, "# shop\n", "# shop\n\n"+design.SkeletonMark+"\n", 1)
	cold := func(doc string) (out string, err error, started bool) {
		t.Helper()
		root, _ := filepath.EvalSymlinks(t.TempDir())
		marker := filepath.Join(root, "a-session-was-started")
		fake := filepath.Join(root, "claude")
		for name, body := range map[string]string{
			"design/DESIGN.md":                  doc,
			"harness/go.mod":                    "module harness\n",
			"harness/coldread/coldread.yaml":    "model: a-model\nverdict: \"VERDICT:\"\n",
			"harness/coldread/comprehension.md": "Explain it.\n",
			"claude":                            "#!/bin/sh\ncat >/dev/null\n: > '" + marker + "'\necho 'VERDICT: PASS'\n",
		} {
			p := filepath.Join(root, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command("go", "run", ".", "-root", root, "-only", "comprehension", "-claude", fake)
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "GIT_") {
				cmd.Env = append(cmd.Env, kv)
			}
		}
		cmd.Env = append(cmd.Env, "GOWORK=off")
		b, err := cmd.CombinedOutput()
		_, statErr := os.Stat(marker)
		return string(b), err, statErr == nil
	}

	out, err, started := cold(aDesign)
	if err != nil || !started || !strings.Contains(out, "comprehension: PASS") {
		t.Fatalf("the fixture does not start a session on a design (%v, started %v):\n%s", err, started, out)
	}

	out, err, started = cold(skeleton)
	if started {
		t.Fatalf("a session was started on a skeleton:\n%s", out)
	}
	if err == nil {
		t.Fatalf("a skeleton was not refused:\n%s", out)
	}
	for _, want := range []string{"no design to test, and no session was started", "design/DESIGN.md is still a skeleton", "first, draft it with  go -C harness run ./cmd/reverse draft"} {
		if !strings.Contains(out, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "comprehension: FAIL") || strings.Contains(out, "VERDICT") {
		t.Errorf("the refusal reads as a verdict:\n%s", out)
	}
}

// The kept results are those of the prompt, the settings and the cases as
// they stand: change any of them and this fails until `coldread -cases` has
// been run again.
func TestTheColdReadsCasesWereTriedWithThisPrompt(t *testing.T) {
	dir := filepath.Join("..", "..", "coldread")
	want, err := fingerprint(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, CasesReport))
	if err != nil {
		t.Fatalf("the cases have never been tried: %v. Run  go -C harness run ./cmd/coldread -cases", err)
	}
	m := fingerprintLine.FindStringSubmatch(string(b))
	if m == nil || m[1] != want {
		t.Fatalf("%s was written for another prompt, model or set of cases (it says %v, they are %s). Run  go -C harness run ./cmd/coldread -cases", CasesReport, m, want)
	}
	cases, err := loadCases(filepath.Join(dir, CasesDir))
	if err != nil {
		t.Fatal(err)
	}
	clear, unclear := 0, 0
	for _, c := range cases {
		if c.Clear {
			clear++
		} else {
			unclear++
		}
	}
	if clear == 0 || unclear == 0 {
		t.Fatalf("the cases must hold both clear designs and unclear ones: %d and %d", clear, unclear)
	}
}

// How the cold read did is counted from what it answered: an unclear design
// is right when failed, a clear one when passed, and anything else is wrong.
func TestTheCasesAreTalliedFromTheAnswers(t *testing.T) {
	cases := []Case{{Name: "a", Clear: true}, {Name: "b"}}
	asked := [][]Answer{{"passed", "failed"}, {"failed", "no verdict line"}}
	got := tally(cases, asked)
	if got != (Tally{Unclear: 2, Failed: 1, Clear: 2, Passed: 1, Steady: 0}) {
		t.Fatalf("tally: %+v", got)
	}
	text := report(cases, asked, session.Settings{Model: "m"}, 2, "0123456789abcdef", "2026-01-01")
	for _, want := range []string{"**1 of 2**", "| a | pass | 1 of 2 | passed; failed |", "fingerprint: 0123456789abcdef"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the report lacks %q:\n%s", want, text)
		}
	}
}

// What a push asks: only the documents the change alters, each of its own
// session; a text that passed is not asked about again; a skeleton is not
// read; and one failure, or one session that could not run, is told apart.
func TestOnlyTheChangedDocumentsAreReadAndAPassIsKept(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	root, _ := filepath.EvalSymlinks(t.TempDir())
	write := func(name, body string) {
		p := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	const doc = "---\nspines:\n  - name: a\n    files: [a/**]\n  - name: b\n    files: [b/**]\n---\n\n# work\n\n## What must always hold\n\n## Decisions\n\n## Files\n"
	write("design/DESIGN.md", doc)
	write("design/spines/a.md", "---\ntests: []\n---\n\n# a\n\nThe rules of a.\n")
	write("design/spines/b.md", "---\ntests: []\n---\n\n# b\n\nThe rules of b.\n")
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-q", "-m", "first")
	base := git("rev-parse", "HEAD")
	write("design/spines/a.md", "---\ntests: []\n---\n\n# a\n\nThe rules of a, changed.\n")
	write("a/code.txt", "code\n")
	git("add", "-A")
	git("commit", "-q", "-m", "second")

	repo, err := design.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	docs, err := changedDocs(root, base, repo)
	if err != nil || len(docs) != 1 || docs[0].Spine != "a" {
		t.Fatalf("the documents the change alters: %+v, %v; want the spine of a alone", docs, err)
	}

	// A document whose lists of files and tests alone changed is not read:
	// a change to code keeps them true.
	write("design/DESIGN.md", strings.Replace(doc, "files: [b/**]", "files: [b/**, c/**]", 1))
	if d, _ := changedDocs(root, base, repo); len(d) != 1 || d[0].Spine != "a" {
		t.Fatalf("a design whose accounting alone changed is to be read cold: %+v", d)
	}

	var seen []string
	say := "VERDICT: FAIL"
	runner := func(model, prompt string) (string, error) {
		seen = append(seen, prompt)
		return "Reasons.\n\n" + say, nil
	}
	kept := filepath.Join(root, ".git", "harness-coldreads.jsonl")
	tst := test{Name: "comprehension", Prompt: "PROMPT"}
	set := session.Settings{Model: "m", Verdict: "VERDICT:"}
	ask := func() []Reading {
		d, _ := changedDocs(root, base, repo)
		return readChanged(repo, doc, d, tst, set, runner, kept)
	}

	got := ask()
	if outcome(got) != 1 || len(seen) != 1 || !strings.Contains(seen[0], "The rules of a, changed.") || strings.Contains(seen[0], "The rules of b.") {
		t.Fatalf("a failed document: outcome %d (%v), %d session(s), handed:\n%v", outcome(got), got[0].Err, len(seen), seen)
	}
	say = "VERDICT: PASS"
	got = ask()
	if outcome(got) != 0 || got[0].Refused != 1 || got[0].Kept || len(seen) != 2 {
		t.Fatalf("the same text, passing after a refusal: %+v, %d session(s)", got[0], len(seen))
	}
	if md := changedMarkdown("work", "required", got, false); !strings.Contains(md, "passed after this same text was refused 1 time(s)") {
		t.Fatalf("a pass after a refusal is not said first:\n%s", md)
	}
	got = ask()
	if outcome(got) != 0 || !got[0].Kept || len(seen) != 2 {
		t.Fatalf("a text that passed was asked about again: %+v, %d session(s)", got[0], len(seen))
	}

	// A session that cannot run is not a verdict.
	write("design/spines/a.md", "---\ntests: []\n---\n\n# a\n\nChanged again.\n")
	git("commit", "-q", "-am", "third")
	repo, _ = design.Load(root)
	runner = func(model, prompt string) (string, error) { return "", errors.New("not logged in") }
	if got = ask(); outcome(got) != 2 {
		t.Fatalf("a session that could not run: outcome %d, want 2", outcome(got))
	}

	// A skeleton is not read at all.
	sk := []Reading{{Path: "design/DESIGN.md"}}
	skeletonDoc := "# work\n\n" + design.SkeletonMark + "\n"
	if got = readChanged(repo, skeletonDoc, sk, tst, set, runner, kept); got[0].Skipped == "" || outcome(got) != 0 {
		t.Fatalf("a skeleton was put to a session: %+v", got[0])
	}
}
