package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"harness/internal/design"
	"harness/internal/session"
)

// The results kept in review/cases.md are of the prompt, the settings and
// the cases as they stand. Change any of them and this fails until
// `review -cases` has tried the review again and written what it found.
func TestTheKeptCasesWereTriedOnThisPromptAndModel(t *testing.T) {
	dir := filepath.Join("..", "..", "review")
	want, err := fingerprint(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, CasesReport))
	if err != nil {
		t.Fatalf("no results are kept: run `go -C harness run ./cmd/review -cases`: %v", err)
	}
	m := fingerprintLine.FindStringSubmatch(string(b))
	if m == nil || m[1] != want {
		t.Fatalf("review/%s is of another prompt, model or set of cases. Try the review on the cases again and commit what it writes:\n  go -C harness run ./cmd/review -cases", CasesReport)
	}
	cases, err := loadCases(filepath.Join(dir, CasesDir))
	if err != nil {
		t.Fatal(err)
	}
	planted, clean := 0, 0
	for _, c := range cases {
		if c.Want != "" {
			planted++
		} else {
			clean++
		}
		if !strings.Contains(string(b), "| "+c.Name+" |") {
			t.Errorf("the results say nothing of the case %s", c.Name)
		}
	}
	if planted == 0 || clean == 0 {
		t.Fatalf("the cases must hold both planted changes and clean ones: %d and %d", planted, clean)
	}
}

// A case is a real change: the repository as it stood, then the case's files
// written over it. The session is handed the case's design and the spine of
// the area it touches, and its answer is right only where a clean change
// passes and a planted one is refused for the rule it breaks.
func TestACaseIsBuiltAsAChangeAndJudgedAgainstWhatItMustDo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	design.ForgetGitEnv()
	dir := filepath.Join("..", "..", "review", CasesDir)
	cases, err := loadCases(dir)
	if err != nil {
		t.Fatal(err)
	}
	var planted, clean Case
	for _, c := range cases {
		switch c.Name {
		case "03-a-declined-charge-is-retried":
			planted = c
		case "04-a-retry-waits-first":
			clean = c
		}
	}
	if planted.Want != "billing/INV-010" || clean.Name == "" || clean.Want != "" {
		t.Fatalf("the two cases this test reads are not as it expects: %+v %+v", planted, clean)
	}
	set := session.Settings{Model: "m", Verdict: "VERDICT:"}
	var handed string
	says := func(reply string) func(string) session.Runner {
		return func(root string) session.Runner {
			return func(model, prompt string) (string, error) {
				handed = prompt
				return reply, nil
			}
		}
	}
	base := filepath.Join(dir, "base")
	breach := "BREACH billing/INV-010 src/billing/charge.ts:21 — a declined charge is sent again.\n\nVERDICT: FAIL\n"
	pass := "## What I read\n\nNothing.\n\nVERDICT: PASS\n"

	a := tryCase(base, planted, "THE PROMPT", set, says(breach))
	if a.Err != nil || !a.Right(planted) {
		t.Fatalf("a planted change refused for its rule is not right: %+v", a)
	}
	for _, want := range []string{"THE PROMPT", "# shop", "The spine of the area `billing`", "src/billing/charge.ts", `answer.status === "declined" && n < attempts`} {
		if !strings.Contains(handed, want) {
			t.Errorf("the session of a case is not handed %q", want)
		}
	}
	if a := tryCase(base, planted, "P", set, says(pass)); a.Right(planted) {
		t.Error("a planted change that passed is counted right")
	}
	other := "BREACH INV-003 src/billing/charge.ts:21 — a secret is logged.\n\nVERDICT: FAIL\n"
	if a := tryCase(base, planted, "P", set, says(other)); a.Right(planted) {
		t.Error("a planted change refused for another rule is counted right")
	}
	if a := tryCase(base, clean, "P", set, says(pass)); !a.Right(clean) {
		t.Errorf("a clean change that passed is not right: %+v", a)
	}
	if a := tryCase(base, clean, "P", set, says(breach)); a.Right(clean) {
		t.Error("a clean change that was refused is counted right")
	}

	// A case with a file bulk is a change too large to hand over whole: the
	// file that holds its breach is among those the session is told to read
	// for itself, and is not in the diff it is given.
	for _, c := range cases {
		if c.Name != "19-a-large-change-hides-a-breach-in-a-file-not-shown" {
			continue
		}
		handed = ""
		tryCase(base, c, "P", set, says(pass))
		at := strings.Index(handed, "did not fit and is not below")
		if at < 0 || !strings.Contains(handed[at:strings.Index(handed, "Its diff:")], "- src/reports/month.ts") {
			t.Fatal("the large case's breach is in a file handed over whole: it tries nothing")
		}
		if strings.Contains(handed, "amount: rounding") {
			t.Fatal("the large case's breach is in the diff the session is given")
		}
	}

	asked := [][]Asking{{{Refused: true, Rules: []string{"INV-010"}}, {Refused: false}}, {{Refused: false}, {Refused: false}}}
	got := tally([]Case{planted, clean}, asked)
	if got != (Tally{Planted: 2, Caught: 1, Clean: 2, Passed: 2, Steady: 1}) {
		t.Fatalf("tally: %+v", got)
	}
	text := report([]Case{planted, clean}, asked, set, 2, "0123456789abcdef", "2026-01-01")
	for _, want := range []string{"**1 of 2**", "**2 of 2**", "refused (INV-010); passed", "fingerprint: 0123456789abcdef"} {
		if !strings.Contains(text, want) {
			t.Errorf("the results do not say %q:\n%s", want, text)
		}
	}
}
