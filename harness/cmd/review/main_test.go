package main

import (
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
	spines := touched(repo, ch.Code)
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
