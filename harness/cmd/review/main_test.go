package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"harness/internal/design"
)

func TestAFindingRefusesOnlyWhereItsRuleAndItsFileAreTheChanges(t *testing.T) {
	reply := strings.Join([]string{
		"## What I read",
		"",
		"```",
		"BREACH INV-012 src/cart/add.ts:14 — writes to the ledger, which only billing may.",
		"BREACH checkout/INV-003 `src/checkout/pay.ts`:7-9 - retries a charge.",
		"- **BREACH** is not a finding written like this",
		"BREACH INV-099 src/cart/add.ts:2 — a rule nobody stated.",
		"BREACH INV-012 src/other/file.ts:1 — a file the change does not touch.",
		"BREACH INV-004 src/cart/add.ts:30 — overruled below.",
		"UNSURE ADR-0007 src/cart/add.ts:45 — cannot tell whether the queue is durable.",
		"UNSTATED src/cart/add.ts — a new dependency on the ledger.",
		"```",
		"",
		"VERDICT: FAIL",
	}, "\n")
	if pass, found := verdictOf(reply, "VERDICT:"); !found || pass {
		t.Fatalf("verdict: pass=%v found=%v", pass, found)
	}
	if _, found := verdictOf("BREACH INV-012 a.ts:1 — x.\n", "VERDICT:"); found {
		t.Fatal("a reply with no verdict line was read as having one")
	}
	ids := map[string]bool{"INV-012": true, "INV-004": true, "ADR-0007": true, "INV-003": true, "checkout/INV-003": true}
	ch := Change{
		Paths: []string{"src/cart/add.ts", "src/checkout/pay.ts", "design/changes/2026-01-01-x.md"},
		Code:  []string{"src/cart/add.ts", "src/checkout/pay.ts"},
		Notes: map[string]string{"design/changes/2026-01-01-x.md": "# X\n\n## Plan\n\n- INV-012 src/cart/add.ts: not under the heading, so it overrules nothing.\n\n## Overruled\n\n- INV-004 `src/cart/add.ts`: the rule is about writes and this is a read.\n- INV-012 src/cart/add.ts:\n"},
	}
	got := judge(parse(reply), ids, ch)
	if len(got) != 7 {
		t.Fatalf("want 7 findings, got %d: %+v", len(got), got)
	}
	counts := 0
	for _, f := range got {
		if f.Counts() {
			counts++
		}
	}
	if counts != 2 || !got[0].Counts() || !got[1].Counts() {
		t.Fatalf("want the first two to refuse and no other, got %d: %+v", counts, got)
	}
	if got[1].Path != "src/checkout/pay.ts" || got[1].Line != "7-9" || got[1].ID != "checkout/INV-003" {
		t.Fatalf("the second finding was misread: %+v", got[1])
	}
	if !strings.Contains(got[2].Unanchored, "define no INV-099") || !strings.Contains(got[3].Unanchored, "not a file this change touches") {
		t.Fatalf("what the session was not given was not said: %+v %+v", got[2], got[3])
	}
	if got[4].Overruled == "" || got[4].Counts() {
		t.Fatalf("a finding overruled with a reason still refuses: %+v", got[4])
	}
	rv := Review{Mode: "required", Findings: got, Change: ch}
	if !rv.Refused() || !strings.Contains(rv.Text(), "REFUSED") || !strings.Contains(rv.Markdown(), "refused the change") {
		t.Fatalf("the review did not refuse:\n%s", rv.Text())
	}
	rv.Findings = got[2:]
	if rv.Refused() || !strings.Contains(rv.Text(), "review: OK") {
		t.Fatalf("findings that do not count refused the change:\n%s", rv.Text())
	}
}

func TestTheReviewerIsHandedTheDesignAndOnlyTheSpinesTheChangeTouches(t *testing.T) {
	repo := &design.Repo{Name: "shop", Body: "- **INV-001** — a rule.\n"}
	repo.Design.Spines = []design.Area{{Name: "cart", Files: []string{"src/cart/**"}}, {Name: "billing", Files: []string{"src/billing/**"}}, {Name: "search", Files: []string{"src/search/**"}}}
	repo.Design.Rules = []design.Rule{{ID: "INV-001"}}
	repo.Spines = []design.Spine{
		{Name: "cart", Path: "design/spines/cart.md", Files: []string{"src/cart/**"}, Doc: "# cart\n\nCART RULES\n", Body: "- **INV-010** — a cart rule.\n", Rules: []design.Rule{{ID: "INV-010"}}},
		{Name: "billing", Path: "design/spines/billing.md", Files: []string{"src/billing/**"}, Doc: "# billing\n\nBILLING RULES\n"},
		{Name: "search", Path: "design/spines/search.md", Files: []string{"src/search/**"}, Doc: "# search\n\n" + design.SkeletonMark + "\n"},
	}
	ch := Change{
		Subjects: []string{"feat: add to cart"},
		Paths:    []string{"src/cart/add.ts", "src/search/find.ts", "design/DESIGN.md"},
		Code:     []string{"src/cart/add.ts", "src/search/find.ts"},
		Diff:     "THE DIFF\n",
		Withheld: []string{"src/cart/big.ts"},
	}
	spines := touched(repo, ch)
	text, handed := compose("THE PROMPT\n", "THE DESIGN\n", repo, spines, ch)
	if strings.Join(handed, " ") != "design/DESIGN.md design/spines/cart.md" {
		t.Fatalf("handed %v: want the design and the one drafted spine the change touches", handed)
	}
	for _, want := range []string{"THE PROMPT", "THE DESIGN", "CART RULES", "INV-001, cart/INV-010", "feat: add to cart", "- src/cart/add.ts", "src/cart/big.ts", "THE DIFF"} {
		if !strings.Contains(text, want) {
			t.Errorf("the session is not given %q", want)
		}
	}
	if strings.Contains(text, "BILLING RULES") {
		t.Error("the session is given the spine of an area the change does not touch")
	}
	ids := defined(repo, spines)
	if !ids["INV-001"] || !ids["cart/INV-010"] || !ids["INV-010"] || ids["INV-099"] {
		t.Fatalf("the ids a finding may cite: %v", ids)
	}
}

// A rule the change weakens refuses it, unless the change's note names the
// rule: weakening one is a decision made on the record. A change to the
// design alone is reviewed, and a change to notes alone has nothing to read.
func TestARuleWeakenedRefusesUnlessTheChangesNoteNamesIt(t *testing.T) {
	reply := "WEAKENED INV-007 design/DESIGN.md:88 — the rule bound every session, and now excepts one.\n" +
		"WEAKENED INV-008 src/cart/add.ts:3 — said of a file that states no rule.\n\nVERDICT: FAIL\n"
	ch := Change{
		Paths:  []string{"design/DESIGN.md", "src/cart/add.ts", "design/changes/2026-01-01-x.md"},
		Code:   []string{"src/cart/add.ts"},
		Design: []string{"design/DESIGN.md"},
		Notes:  map[string]string{"design/changes/2026-01-01-x.md": "# X\n\n## Plan\n\nAdd to the cart.\n"},
	}
	// INV-007 need not be defined any more: the change may have removed it.
	got := judge(parse(reply), map[string]bool{}, ch)
	if len(got) != 2 || !got[0].Counts() || got[1].Counts() || got[1].Unanchored == "" {
		t.Fatalf("want the first to refuse and the second not to count: %+v", got)
	}
	rv := Review{Mode: "required", Findings: got, Change: ch}
	if !rv.Refused() || !strings.Contains(rv.Text(), "INV-007 is weakened, and the change's note does not name it") {
		t.Fatalf("a rule weakened in passing was not refused:\n%s", rv.Text())
	}

	ch.Notes["design/changes/2026-01-01-x.md"] += "\nINV-007 now excepts the surveying session, because it writes its own draft.\n"
	got = judge(parse(reply), map[string]bool{}, ch)
	rv = Review{Mode: "required", Findings: got, Change: ch}
	if rv.Refused() || got[0].Stated == "" {
		t.Fatalf("a rule weakened on the record refused the change: %+v", got[0])
	}
	if md := rv.Markdown(); !strings.Contains(md, "1 rule(s) are weakened by this change") {
		t.Fatalf("the pull request does not put the weakened rule first:\n%s", md)
	}

	if !(Change{Design: []string{"design/DESIGN.md"}}).Reviewable() {
		t.Error("a change to the design alone has nothing to review")
	}
	if (Change{Paths: []string{"design/changes/2026-01-01-x.md"}}).Reviewable() {
		t.Error("a change to notes alone is reviewed")
	}
	if !isRules("design/spines/cart.md") || isRules("design/changes/2026-01-01-x.md") {
		t.Error("which documents state rules is misread")
	}
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// The check on the server takes a pull request for reviewed only where its
// text records a review of its head that passed, made by the claude tool on
// the configured model. The default branch merged in since does not undo a
// review; a new commit of the change's own does.
func TestAPullRequestIsReviewedOnlyWhereItRecordsAReviewOfItsHead(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	design.ForgetGitEnv()
	dir := t.TempDir()
	commit := func(file, subject string) string {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(subject), 0o644); err != nil {
			t.Fatal(err)
		}
		gitIn(t, dir, "add", "-A")
		gitIn(t, dir, "commit", "-q", "-m", subject)
		return gitIn(t, dir, "rev-parse", "HEAD")
	}
	gitIn(t, dir, "init", "-q", "-b", "main")
	commit("a", "the first")
	gitIn(t, dir, "checkout", "-q", "-b", "feat/x")
	head := commit("b", "the change")
	record := func(sha, verdict, model, by string) string {
		rv := Review{Model: model, Change: Change{Head: sha, Code: []string{"b"}}}
		if by != byClaude {
			rv.Bin = "/tmp/fake"
		}
		if verdict == "refused" {
			rv.Mode = "required"
			rv.Findings = []Finding{{Kind: "BREACH", ID: "INV-001", Path: "b"}}
		}
		return "Some words.\n\n" + rv.Marker() + "\n"
	}
	for _, c := range []struct{ name, text, want string }{
		{"a passing review of the head", record(head, "pass", "m", byClaude), ""},
		{"no record at all", "A pull request opened by hand.", "records no review"},
		{"a stand-in for the claude tool", record(head, "pass", "m", byStandIn), "put in place of the claude tool"},
		{"another model", record(head, "pass", "other", byClaude), "reviews with m"},
		{"a refusal", record(head, "refused", "m", byClaude), "did not pass"},
	} {
		err := recorded(dir, c.text, head, rev(dir, "main"), "m")
		if (c.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}

	// The default branch moves on and is merged in: still the change reviewed.
	text := record(head, "pass", "m", byClaude)
	gitIn(t, dir, "checkout", "-q", "main")
	commit("c", "someone else's change")
	gitIn(t, dir, "checkout", "-q", "feat/x")
	gitIn(t, dir, "merge", "-q", "--no-ff", "-m", "merge main", "main")
	merged := gitIn(t, dir, "rev-parse", "HEAD")
	if err := recorded(dir, text, merged, rev(dir, "main"), "m"); err != nil {
		t.Errorf("merging the default branch in undid the review: %v", err)
	}
	// A commit of the change's own since the review was not reviewed.
	later := commit("d", "one more thing")
	if err := recorded(dir, text, later, rev(dir, "main"), "m"); err == nil {
		t.Error("a commit made after the review passes as reviewed")
	}
}

// A change refused and then passed with no line changed was asked again
// until the answer suited. The pass says so, to whoever merges.
func TestCodeRefusedAndThenPassedUnchangedSaysSo(t *testing.T) {
	log := filepath.Join(t.TempDir(), "reviews.jsonl")
	remember(log, Asked{Tree: "t1", Verdict: "refused", Findings: []string{"INV-001 app/main.txt:4: adds the word four"}})
	remember(log, Asked{Tree: "t2", Verdict: "refused"})
	remember(log, Asked{Tree: "t1", Verdict: "pass"})
	before := refusedBefore(log, "t1")
	if len(before) != 1 || len(refusedBefore(log, "t3")) != 0 {
		t.Fatalf("the earlier refusals of a tree: %+v", before)
	}
	rv := Review{Mode: "required", Model: "m", Change: Change{Head: "abc", Code: []string{"app/main.txt"}}, Before: before}
	md := rv.Markdown()
	for _, want := range []string{"refused 1 time(s) before it passed, with no line changed", "adds the word four", "<!-- design-review head=abc verdict=pass model=m by=claude -->"} {
		if !strings.Contains(md, want) {
			t.Errorf("the pull request does not say %q:\n%s", want, md)
		}
	}
	rv.Bin = "/tmp/fake"
	if md := rv.Markdown(); !strings.Contains(md, "put in place of the claude tool") || !strings.Contains(md, "by=stand-in") {
		t.Errorf("a session that was not the claude tool is not said to be:\n%s", md)
	}
}
