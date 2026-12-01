package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"harness/internal/design"
)

const ruledHead = `---
files:
  - src/**
  - docs/**
rules:
  - id: INV-001
    files: ['src/**/*.ts']
    except: [src/billing/**]
    forbid: 'from "(\.\./)+billing'
---

# shop

- **INV-001** — Nothing outside billing reaches into billing.
`

func day(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func failures(res *Result) string { return strings.Join(res.Failures, "\n") }

func reload(t *testing.T, repo *design.Repo) *design.Repo {
	t.Helper()
	r, err := design.Load(repo.Root)
	if err != nil {
		t.Fatal(err)
	}
	r.Name = repo.Name
	return r
}

func putFile(t *testing.T, repo *design.Repo, p, s string) {
	t.Helper()
	p = filepath.Join(repo.Root, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestARuleRefusesABreachThatIsNotOnItsList(t *testing.T) {
	repo := spined(t, ruledHead, nil, map[string]string{
		"src/cart/add.ts":      "import { charge } from \"../billing/charge\"\n",
		"src/billing/total.ts": "import { rate } from \"../billing/rate\"\n",
		"src/cart/sum.ts":      "export const sum = 1\n",
	})
	res := runChecksOn(repo, day("2026-01-01"))
	if !strings.Contains(failures(res), "INV-001: src/cart/add.ts:1:") {
		t.Fatalf("the breach was not refused:\n%s", failures(res))
	}
	if strings.Contains(failures(res), "src/billing/total.ts") {
		t.Fatalf("a file the rule leaves out was read:\n%s", failures(res))
	}
	if !strings.Contains(failures(res), "-known INV-001") {
		t.Fatalf("the refusal does not say how the rule is adopted:\n%s", failures(res))
	}

	// Adopted: what is there is known, and allowed.
	if err := recordKnown(repo, nil, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if res := runChecksOn(repo, day("2026-01-01")); res.failed() {
		t.Fatalf("a known breach was refused:\n%s", failures(res))
	}

	// A second breach in the same file is new, though the first is known,
	// and the first is still known when lines above it move.
	putFile(t, repo, "src/cart/add.ts", "// moved\nimport { charge } from \"../billing/charge\"\nimport { refund } from \"../billing/refund\"\n")
	res = runChecksOn(reload(t, repo), day("2026-01-01"))
	if len(res.Failures) != 1 || !strings.Contains(res.Failures[0], "src/cart/add.ts:3:") {
		t.Fatalf("want the one new breach refused, got:\n%s", failures(res))
	}
}

func TestARuleOnlyWarnsBeforeItsDay(t *testing.T) {
	head := strings.Replace(ruledHead, "    forbid:", "    from: 2026-06-01\n    forbid:", 1)
	repo := spined(t, head, nil, map[string]string{"src/cart/add.ts": "import { charge } from \"../billing/charge\"\n"})
	res := runChecksOn(repo, day("2026-05-31"))
	if res.failed() {
		t.Fatalf("refused before its day:\n%s", failures(res))
	}
	if len(res.Warnings) == 0 || !strings.Contains(res.Warnings[0], "src/cart/add.ts:1:") {
		t.Fatalf("the breach was not said: %v", res.Warnings)
	}
	if res.Rules[0].From != "2026-06-01" {
		t.Fatalf("the report does not carry the day: %+v", res.Rules[0])
	}
	if res := runChecksOn(repo, day("2026-06-01")); !res.failed() {
		t.Fatal("not refused on its day")
	}
}

func TestAMendedBreachMustComeOffTheList(t *testing.T) {
	repo := spined(t, ruledHead, nil, map[string]string{"src/cart/add.ts": "import { charge } from \"../billing/charge\"\nimport { refund } from \"../billing/refund\"\n"})
	if err := recordKnown(repo, []string{"INV-001"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	putFile(t, repo, "src/cart/add.ts", "import { charge } from \"../billing/charge\"\n")
	repo = reload(t, repo)
	res := runChecksOn(repo, day("2026-01-01"))
	if !strings.Contains(failures(res), "1 breach(es) on design/rules/INV-001.known are mended") {
		t.Fatalf("a mended breach left on the list was not refused:\n%s", failures(res))
	}
	if err := recordKnown(repo, nil, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if res := runChecksOn(repo, day("2026-01-01")); res.failed() {
		t.Fatalf("still refused once the list was brought in line:\n%s", failures(res))
	}
	b, _ := os.ReadFile(filepath.Join(repo.Root, "design/rules/INV-001.known"))
	if strings.Contains(string(b), "refund") || !strings.Contains(string(b), "charge") {
		t.Fatalf("the list is not the one breach left:\n%s", b)
	}
}

func TestRecordingNeverAddsABreachToAnExistingList(t *testing.T) {
	repo := spined(t, ruledHead, nil, map[string]string{"src/cart/add.ts": "import { charge } from \"../billing/charge\"\n"})
	if err := recordKnown(repo, nil, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	putFile(t, repo, "src/cart/new.ts", "import { refund } from \"../billing/refund\"\n")
	repo = reload(t, repo)
	var said strings.Builder
	if err := recordKnown(repo, nil, &said); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(said.String(), "1 new breach(es) are not added") {
		t.Fatalf("recording did not say it left the new breach out: %s", said.String())
	}
	if res := runChecksOn(repo, day("2026-01-01")); !strings.Contains(failures(res), "src/cart/new.ts:1:") {
		t.Fatalf("the new breach was let through:\n%s", failures(res))
	}
}

func TestACheckBelongsToARuleTheDocumentStates(t *testing.T) {
	for name, tc := range map[string]struct{ from, to, want string }{
		"an id the document does not define": {"id: INV-001", "id: INV-009", "INV-009 is checked and not defined there"},
		"two checks in one":                  {"    forbid:", "    require: 'x'\n    forbid:", "exactly one of"},
		"a pattern that does not compile":    {`'from "(\.\./)+billing'`, `'from ('`, "missing closing"},
		"a day that is not one":              {"    forbid:", "    from: soon\n    forbid:", "is not a date"},
	} {
		repo := spined(t, strings.Replace(ruledHead, tc.from, tc.to, 1), nil, map[string]string{"src/a.ts": "x\n"})
		if res := runChecksOn(repo, day("2026-01-01")); !strings.Contains(failures(res), tc.want) {
			t.Errorf("%s: want a refusal holding %q, got:\n%s", name, tc.want, failures(res))
		}
	}
}

func TestASpinesRuleReadsOnlyItsArea(t *testing.T) {
	spine := "---\nrules:\n  - id: INV-001\n    forbid: 'console\\.log'\n---\n\n# cart\n\n- **INV-001** — The cart logs through the logger.\n"
	other := "---\n---\n\n# checkout\n"
	repo := spined(t, shopHead, map[string]string{"cart": spine, "checkout": other}, map[string]string{
		"package.json":        "{}\n",
		"src/cart/add.ts":     "console.log(1)\n",
		"src/checkout/pay.ts": "console.log(2)\n",
	})
	res := runChecksOn(repo, day("2026-01-01"))
	if !strings.Contains(failures(res), "cart/INV-001: src/cart/add.ts:1:") {
		t.Fatalf("the area's breach was not refused under the area's name:\n%s", failures(res))
	}
	if strings.Contains(failures(res), "src/checkout/pay.ts") {
		t.Fatalf("a spine's rule read another area:\n%s", failures(res))
	}
	if err := recordKnown(repo, []string{"cart/INV-001"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repo.Root, "design/rules/cart/INV-001.known")); err != nil {
		t.Fatalf("an area's list is kept under its name: %v", err)
	}
}

func TestNoFileMayBeWhereTheRuleSaysNone(t *testing.T) {
	head := "---\nfiles: [src/**]\nrules:\n  - id: INV-001\n    absent: ['**/*.proto']\n---\n\n# shop\n\n- **INV-001** — No interface is defined here.\n"
	repo := spined(t, head, nil, map[string]string{"src/api/cart.proto": "syntax = \"proto3\";\n", "src/api/cart.ts": "x\n"})
	res := runChecksOn(repo, day("2026-01-01"))
	if !strings.Contains(failures(res), "INV-001: src/api/cart.proto: is there") || strings.Contains(failures(res), "cart.ts") {
		t.Fatalf("want the one file refused, got:\n%s", failures(res))
	}
}

func TestADocumentOverItsSizeIsSaidAndNotRefused(t *testing.T) {
	head := "---\nfiles: [src/**]\nsize: 10\n---\n\n# shop\n" + strings.Repeat("\nA line.\n", 20)
	repo := spined(t, head, nil, map[string]string{"src/a.ts": "x\n"})
	res := runChecksOn(repo, day("2026-01-01"))
	if res.failed() {
		t.Fatalf("a long document was refused:\n%s", failures(res))
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "over the 10") {
		t.Fatalf("the size was not said: %v", res.Warnings)
	}
	if len(res.Sizes) != 1 || res.Sizes[0].Lines < 40 {
		t.Fatalf("the document was not weighed: %+v", res.Sizes)
	}
}

func TestADocumentHasNoSizeTheRepositoryDidNotSetItself(t *testing.T) {
	head := "---\nfiles: [src/**]\n---\n\n# shop\n" + strings.Repeat("\nA line.\n", 2000)
	repo := spined(t, head, nil, map[string]string{"src/a.ts": "x\n"})
	res := runChecksOn(repo, day("2026-01-01"))
	if res.failed() || len(res.Warnings) != 0 {
		t.Fatalf("a long document with no size set was spoken of: %v %v", res.Failures, res.Warnings)
	}
	if len(res.Sizes) != 1 || res.Sizes[0].Lines < 4000 {
		t.Fatalf("the document was not weighed: %+v", res.Sizes)
	}
	if strings.Contains(res.Markdown(repo), "(over") {
		t.Fatalf("the report says it is over a size nobody set:\n%s", res.Markdown(repo))
	}
}

func TestAReplacedDocumentStillThereIsNamed(t *testing.T) {
	head := "---\nfiles: [src/**, docs/**]\nreplaces: [docs/ARCHITECTURE.md, docs/rules]\n---\n\n# shop\n"
	repo := spined(t, head, nil, map[string]string{"src/a.ts": "x\n", "docs/ARCHITECTURE.md": "old\n"})
	res := runChecksOn(repo, day("2026-01-01"))
	if res.failed() {
		t.Fatalf("refused:\n%s", failures(res))
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "docs/ARCHITECTURE.md is still there") {
		t.Fatalf("want the one document still there named, got: %v", res.Warnings)
	}
}

// One document takes over an old one's rules. An old document listed under
// replaces: by the design and by a spine is said, so that whoever deletes it
// knows which of the two holds what it said.
func TestAnOldDocumentIsReplacedByOneDocument(t *testing.T) {
	head := "---\nfiles: [src/**, docs/**]\nspines:\n  - name: cart\n    files: [src/cart/**]\nreplaces: [docs/ARCHITECTURE.md]\n---\n\n# shop\n"
	spine := "---\ntests: []\nreplaces: [docs/ARCHITECTURE.md]\n---\n\n# cart\n"
	repo := spined(t, head, map[string]string{"cart": spine}, map[string]string{"src/cart/a.ts": "x\n", "src/b.ts": "x\n"})
	res := runChecksOn(repo, day("2026-01-01"))
	if res.failed() {
		t.Fatalf("refused:\n%s", failures(res))
	}
	if said := strings.Join(res.Warnings, "\n"); !strings.Contains(said, "docs/ARCHITECTURE.md is under replaces: in both design/DESIGN.md and design/spines/cart.md") {
		t.Fatalf("a document two documents claim was not said: %v", res.Warnings)
	}
}

func TestTheReportCarriesEachRuleAndWhatItFound(t *testing.T) {
	repo := spined(t, ruledHead, nil, map[string]string{"src/cart/add.ts": "import { charge } from \"../billing/charge\"\n"})
	res := runChecksOn(repo, day("2026-01-01"))
	md := res.Markdown(repo)
	for _, want := range []string{"shop is refused", "| INV-001 | forbid | in force | 1 | 0 |", "### Refused", "src/cart/add.ts:1:", "| design/DESIGN.md |"} {
		if !strings.Contains(md, want) {
			t.Errorf("the report lacks %q:\n%s", want, md)
		}
	}
	sum := filepath.Join(t.TempDir(), "summary.md")
	t.Setenv("GITHUB_STEP_SUMMARY", sum)
	out := filepath.Join(t.TempDir(), "report.md")
	if err := writeReport(md, out); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{sum, out} {
		if b, _ := os.ReadFile(p); string(b) != md {
			t.Errorf("%s does not hold the report", p)
		}
	}
}

func TestAKnownBreachIsFollowedWhenItsFileMoves(t *testing.T) {
	repo := spined(t, ruledHead, nil, map[string]string{"src/cart/add.ts": "import { charge } from \"../billing/charge\"\n"})
	if err := recordKnown(repo, nil, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	os.Rename(filepath.Join(repo.Root, "src/cart/add.ts"), filepath.Join(repo.Root, "src/cart/put.ts"))
	putFile(t, repo, "src/cart/extra.ts", "import { refund } from \"../billing/refund\"\n")
	repo = reload(t, repo)
	res := runChecksOn(repo, day("2026-01-01"))
	if !strings.Contains(failures(res), "1 known breach(es) are now in another file") {
		t.Fatalf("a moved breach was not told apart from a new one:\n%s", failures(res))
	}
	if !strings.Contains(failures(res), "src/cart/extra.ts:1:") || strings.Contains(failures(res), "INV-001: src/cart/put.ts") {
		t.Fatalf("want only the breach that is new refused as new:\n%s", failures(res))
	}
	if err := recordKnown(repo, nil, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(repo.Root, "design/rules/INV-001.known"))
	if !strings.Contains(string(b), "src/cart/put.ts: ") || strings.Contains(string(b), "add.ts") || strings.Contains(string(b), "refund") {
		t.Fatalf("the list did not follow the breach, or took the new one:\n%s", b)
	}
	res = runChecksOn(repo, day("2026-01-01"))
	if len(res.Failures) != 1 || !strings.Contains(failures(res), "src/cart/extra.ts:1:") {
		t.Fatalf("after following, only the new breach is refused:\n%s", failures(res))
	}
}

func TestAnInvariantIsHeldByACheckATestOrTheReviewAndNeverByNothing(t *testing.T) {
	body := "\n# shop\n\n- **INV-001** — Every file is accounted for. *(the checker)*\n- **INV-002** — The cart never imports billing.\n- **INV-003** — A charge is made once.\n  *(test: TestAChargeIsMadeOnce)*\n- **INV-004** — Only billing writes the ledger. *(read at review)*\n"
	head := "---\nfiles: [src/**]\ntests: [TestAChargeIsMadeOnce]\nrules:\n  - id: INV-002\n    files: ['src/cart/**']\n    forbid: 'billing'\n%s---\n"
	files := map[string]string{"src/cart/add.ts": "x\n", "src/pay_test.go": "func TestAChargeIsMadeOnce() {}\n"}

	res := runChecksOn(spined(t, fmt.Sprintf(head, "")+body, nil, files), day("2026-01-01"))
	if res.failed() {
		t.Fatalf("refused:\n%s", failures(res))
	}
	if h := res.Held; h.Check != 2 || h.Test != 1 || h.Review != 1 || len(h.Nothing) != 0 {
		t.Fatalf("held: %+v", h)
	}

	// With the review switched off, the rule only a reader could hold is
	// held by nothing, and that is refused.
	res = runChecksOn(spined(t, fmt.Sprintf(head, "review: off\n")+body, nil, files), day("2026-01-01"))
	if len(res.Failures) != 1 || !strings.Contains(res.Failures[0], "INV-004 is held by nothing") {
		t.Fatalf("want INV-004 refused as held by nothing, got: %v", res.Failures)
	}

	// As advice, it is said.
	res = runChecksOn(spined(t, fmt.Sprintf(head, "review: advice\n")+body, nil, files), day("2026-01-01"))
	if res.failed() || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "held only by the review") {
		t.Fatalf("advice: %v %v", res.Failures, res.Warnings)
	}
}

// A repository keeps no notes: one that still has them is told they are no
// longer read, and nothing in them is.
func TestNotesAreNoLongerReadAndTheCheckerSaysSo(t *testing.T) {
	files := map[string]string{"src/a.ts": "x\n", "design/changes/2026-02-01-x.md": "# X\n\nNo parts at all.\n"}
	res := runChecksOn(spined(t, "---\nfiles: [src/**]\nnotes:\n  from: 2026-01-01\n  sections: [Problem, Plan]\nserves:\n  - name: billing.v1.BillingService.Settle\n    test: TestNoSuchTest\n---\n\n# shop\n\n- **INV-004** — Only billing writes the ledger. *(the review)*\n", nil, files), day("2026-03-01"))
	if res.failed() {
		t.Fatalf("a note without its parts was refused, though notes are not read:\n%s", failures(res))
	}
	// Nor does the harness have rules of its own for interface definitions:
	// a design that still has serves: is told it is not read, and a test it
	// names is not looked for.
	if said := strings.Join(res.Notices, "\n"); !strings.Contains(said, "serves: in design/DESIGN.md is no longer read") {
		t.Fatalf("a design that still has serves: was not told it is not read: %q", said)
	}
	if said := strings.Join(res.Notices, "\n"); !strings.Contains(said, "design/changes holds 1 note(s), and notes are no longer read") {
		t.Fatalf("a repository that still keeps notes was not told they are not read: %q", said)
	}
}

// A new breach is never let through by adding it to the rule's list. A line
// added to a list in a change is refused, unless the rule's own check changed
// in that change and the list was recorded afresh; and where the list cannot
// be compared with the default branch at all, that is refused, not passed.
func TestAListLengthenedByHandIsRefused(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	design.ForgetGitEnv()
	repo := spined(t, ruledHead, nil, map[string]string{"src/cart/add.ts": "import { charge } from \"../billing/charge\"\n"})
	if err := recordKnown(repo, nil, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo.Root, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-q", "-m", "the rule adopted")
	git("checkout", "-q", "-b", "feat/refunds")
	t.Setenv("HARNESS_BASE", "main")

	// The change adds a breach, and its author adds it to the list.
	const list = "design/rules/INV-001.known"
	putFile(t, repo, "src/cart/new.ts", "import { refund } from \"../billing/refund\"\n")
	was, err := os.ReadFile(filepath.Join(repo.Root, list))
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, repo, list, string(was)+"src/cart/new.ts: import { refund } from \"../billing/refund\"\n")
	git("add", "-A")
	git("commit", "-q", "-m", "refunds")
	res := runChecksOn(reload(t, repo), day("2026-01-01"))
	if !strings.Contains(failures(res), "1 breach(es) were added to "+list+" in this change, and the rule's check did not change") {
		t.Fatalf("a breach let through by listing it was not refused:\n%s\n%v", failures(res), res.Warnings)
	}

	// The same growth where the rule's check was widened in the change is
	// said, and not refused.
	doc, _ := os.ReadFile(filepath.Join(repo.Root, "design/DESIGN.md"))
	putFile(t, repo, "design/DESIGN.md", strings.Replace(string(doc), "except: [src/billing/**]", "except: [src/billing/**, src/ledger/**]", 1))
	res = runChecksOn(reload(t, repo), day("2026-01-01"))
	if strings.Contains(failures(res), "were added") || !strings.Contains(strings.Join(res.Warnings, "\n"), "with the rule's check changed in it") {
		t.Fatalf("a list recorded afresh for a changed check: failures %q, warnings %q", failures(res), res.Warnings)
	}
	putFile(t, repo, "design/DESIGN.md", string(doc))

	// A clone that cannot see where the change branched from: with a remote,
	// refused; with nowhere it is pushed to, there is nothing to compare.
	t.Setenv("HARNESS_BASE", "")
	res = runChecksOn(reload(t, repo), day("2026-01-01"))
	if strings.Contains(failures(res), "cannot be compared") {
		t.Fatalf("a repository with no remote was refused for having no default branch:\n%s", failures(res))
	}
	git("remote", "add", "origin", filepath.Join(t.TempDir(), "nowhere.git"))
	res = runChecksOn(reload(t, repo), day("2026-01-01"))
	if !strings.Contains(failures(res), list+" cannot be compared with the default branch") {
		t.Fatalf("a list that could not be compared was passed:\n%s", failures(res))
	}
}

// A change alters the design or the code, and never both: code is held to a
// design a person has approved, so a rule is not rewritten beside the code
// that needed it rewritten. The lists that account for the code, files: and
// tests:, are no part of what was approved and change with the code.
func TestAChangeAltersTheDesignOrTheCodeAndNeverBoth(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	design.ForgetGitEnv()
	const head = "---\nfiles: [src/**]\ntests: []\nreview: required\n---\n\n# shop\n\n- **INV-004** — Only billing writes the ledger. *(the review)*\n"
	repo := spined(t, head, nil, map[string]string{"src/a.ts": "x\n", "README.md": "# shop\n"})
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo.Root, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(repo.Root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check := func() *Result {
		t.Helper()
		r, err := design.Load(repo.Root)
		if err != nil {
			t.Fatal(err)
		}
		return runChecksOn(r, day("2026-03-01"))
	}
	refused := func(res *Result) bool {
		return strings.Contains(failures(res), "alters the design (design/DESIGN.md) and code the design accounts for (src/")
	}
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-q", "-m", "as approved")
	t.Setenv("HARNESS_BASE", "main")
	git("checkout", "-q", "-b", "feat/x")

	// Code alone, with the lists that account for it: a new path and a test.
	write("lib/b.ts", "y\n")
	write("src/a.ts", "x\ny\n")
	write("design/DESIGN.md", strings.Replace(head, "files: [src/**]\ntests: []", "files: [src/**, lib/**]\ntests: []", 1))
	if res := check(); refused(res) {
		t.Fatalf("code with its accounting was refused:\n%s", failures(res))
	}
	// The design alone: a rule loosened, and no code.
	git("checkout", "-q", "--", ".")
	os.RemoveAll(filepath.Join(repo.Root, "lib"))
	loosened := strings.Replace(head, "Only billing writes", "Billing mostly writes", 1)
	write("design/DESIGN.md", loosened)
	if res := check(); refused(res) {
		t.Fatalf("a change to the design alone was refused:\n%s", failures(res))
	}
	// Both: the rule loosened beside the code, not yet committed.
	write("src/a.ts", "writes the ledger\n")
	if res := check(); !refused(res) {
		t.Fatalf("a rule loosened beside the code was not refused:\n%s", failures(res))
	}
	// And committed, it is refused the same.
	git("add", "-A")
	git("commit", "-q", "-m", "both")
	if res := check(); !refused(res) {
		t.Fatalf("a rule loosened beside the code, committed, was not refused:\n%s", failures(res))
	}
	// A switch is design too: the review turned off beside code.
	write("design/DESIGN.md", strings.Replace(head, "review: required", "review: advice", 1))
	if res := check(); !refused(res) {
		t.Fatalf("the review switched to advice beside code was not refused:\n%s", failures(res))
	}
	// Where the default branch cannot be read and there is somewhere this is
	// pushed to, a changed design is refused, not passed unseen.
	// Where the default branch is known and shares no history with this
	// change, as in a clone of one commit's depth, a changed design is
	// refused, not passed unseen. Where no default branch is known at all
	// there is nothing approved yet, and nothing to refuse.
	git("checkout", "-q", "--orphan", "elsewhere")
	git("commit", "-q", "--allow-empty", "-m", "another history")
	git("checkout", "-q", "-f", "feat/x")
	write("design/DESIGN.md", strings.Replace(head, "review: required", "review: advice", 1))
	t.Setenv("HARNESS_BASE", "elsewhere")
	if res := check(); !strings.Contains(failures(res), "the design cannot be compared with the default branch") {
		t.Fatalf("a design that could not be compared was passed:\n%s", failures(res))
	}
	t.Setenv("HARNESS_BASE", "no-such-ref")
	if res := check(); strings.Contains(failures(res), "cannot be compared") {
		t.Fatalf("a repository that knows no default branch was refused:\n%s", failures(res))
	}
	t.Setenv("HARNESS_BASE", "main")
	// A file the design does not account for is not code it governs.
	write("design/DESIGN.md", loosened)
	git("checkout", "-q", "main", "--", "src/a.ts")
	write("README.md", "# shop, described\n")
	if res := check(); refused(res) {
		t.Fatalf("the design changed beside a file it does not account for was refused:\n%s", failures(res))
	}
}
