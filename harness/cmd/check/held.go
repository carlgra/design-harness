package main

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"harness/internal/design"
)

// Held is how the invariants of the design and its spines are held to the
// code: how many by a check the checker runs, how many by a test they name,
// and how many by the review of each change, which is what holds a rule no
// machine can prove.
type Held struct {
	Check, Test, Review int
	// Nothing are the invariants held by none of the three: the design has
	// the review switched off, and they have no check and name no test.
	Nothing []string
}

var namesTest = regexp.MustCompile("(?i)\\btest:\\s*`?[A-Za-z_][A-Za-z0-9_]*")

// checkHeld says how each invariant is held. A rule is written down to be
// kept, so each is held by something: a check where one can be written, a
// named test, and otherwise the review of every change. Where the design
// switches the review off, an invariant with neither a check nor a test is
// held by nothing, and that is refused: it is a wish, and reads exactly like
// a rule.
func checkHeld(repo *design.Repo, res *Result) {
	mode := repo.Design.Reviewed()
	count := func(doc, body string, rules []design.Rule, name func(string) string) {
		checked := map[string]bool{}
		for _, r := range rules {
			checked[r.ID] = true
		}
		for _, s := range design.Stated(body) {
			if !strings.HasPrefix(s.ID, "INV-") {
				continue
			}
			switch {
			case checked[s.ID] || strings.Contains(s.Text, "the checker"):
				res.Held.Check++
			case namesTest.MatchString(s.Text):
				res.Held.Test++
			case mode == "off":
				res.Held.Nothing = append(res.Held.Nothing, name(s.ID))
				res.fail("%s: %s is held by nothing: the design says review: off, and the rule has no check (rules:) and names no test. Give it one, or let the review hold it", doc, s.ID)
			default:
				res.Held.Review++
			}
		}
	}
	count(design.DocPath, repo.Body, repo.Design.Rules, func(id string) string { return id })
	for i := range repo.Spines {
		sp := &repo.Spines[i]
		if sp.Err != nil {
			continue
		}
		count(sp.Path, sp.Body, sp.Rules, func(id string) string { return sp.Name + "/" + id })
	}
	if res.Held.Review > 0 && mode == "advice" {
		res.warn("%d invariant(s) are held only by the review of each change, and the design says review: advice: a change that breaks one is said and not refused", res.Held.Review)
	}
}

// reportHeld is the line a run prints of how the invariants are held.
func (r *Result) reportHeld(w io.Writer) {
	h := r.Held
	n := h.Check + h.Test + h.Review + len(h.Nothing)
	if n == 0 {
		return
	}
	fmt.Fprintf(w, "harness: %d invariant(s): %d held by a check, %d by a test they name, %d by the review of each change", n, h.Check, h.Test, h.Review)
	if len(h.Nothing) > 0 {
		fmt.Fprintf(w, ", %d by nothing", len(h.Nothing))
	}
	fmt.Fprintln(w)
	if r.Overrules > 0 {
		fmt.Fprintf(w, "harness: %d finding(s) of the review overruled, in %d note(s)\n", r.Overrules, r.Overruling)
	}
}
