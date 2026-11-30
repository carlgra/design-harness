package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// A review is kept in two places, so that it cannot be gone around unseen.
//
// The pull request carries its record: one line, in a comment of the
// Markdown, naming the commit reviewed, the verdict, the model, and whether
// the session was the claude tool or something put in its place. The check
// that runs on the server reads it, and refuses a pull request whose head has
// no such record: one opened without safe-push was never reviewed.
//
// The repository's own git directory keeps each answer, by the tree that was
// read. A change refused and then passed with no line changed was asked again
// until the answer suited, and the pass says so.

// By is who ran the session: the claude tool, or something else.
const (
	byClaude  = "claude"
	byStandIn = "stand-in"
)

// Verdict is the review's outcome in one word, as its record carries it.
func (r Review) Verdict() string {
	switch {
	case r.Err != nil:
		return "unreviewed"
	case !r.Change.Reviewable():
		return "nothing"
	case r.Refused() && r.Mode == "required":
		return "refused"
	case r.Refused():
		return "advice"
	}
	return "pass"
}

// By reports who ran the session.
func (r Review) By() string {
	if r.Bin == "" || r.Bin == "claude" {
		return byClaude
	}
	return byStandIn
}

// Marker is the record of the review, as one line of the pull request.
func (r Review) Marker() string {
	return fmt.Sprintf("<!-- design-review head=%s verdict=%s model=%s by=%s -->", r.Change.Head, r.Verdict(), r.Model, r.By())
}

var markerRe = regexp.MustCompile(`<!-- design-review head=([0-9a-f]{7,64}) verdict=(\S+) model=(\S+) by=(\S+) -->`)

// Record is one review's record, read back.
type Record struct{ Head, Verdict, Model, By string }

// records reads every record in a pull request's text, in order.
func records(text string) []Record {
	var out []Record
	for _, m := range markerRe.FindAllStringSubmatch(text, -1) {
		out = append(out, Record{Head: m[1], Verdict: m[2], Model: m[3], By: m[4]})
	}
	return out
}

// covers reports whether a review of the commit was reviewed is a review of
// head: it is head, or every commit since is the default branch merged in,
// which a person does with one button and which adds nothing of the change's
// own.
func covers(root, was, head, base string) bool {
	if was == head {
		return true
	}
	if _, err := git(root, "merge-base", "--is-ancestor", was, head); err != nil {
		return false
	}
	args := []string{"rev-list", "--no-merges", was + ".." + head}
	if base != "" {
		args = append(args, "^"+base)
	}
	out, err := git(root, args...)
	return err == nil && strings.TrimSpace(out) == ""
}

// recorded decides whether a pull request's text records a review of head
// that passed, made by the claude tool on the model this repository reviews
// with. Where it does not, it says why.
func recorded(root, text, head, base, model string) error {
	var why []string
	for _, rec := range records(text) {
		was := rev(root, rec.Head)
		switch {
		case was == "" || !covers(root, was, head, base):
			continue
		case rec.By != byClaude:
			why = append(why, "the review recorded was run by something put in place of the claude tool")
		case rec.Model != model:
			why = append(why, fmt.Sprintf("the review recorded was made by %s, and this repository reviews with %s", rec.Model, model))
		case rec.Verdict != "pass" && rec.Verdict != "nothing":
			why = append(why, "the review recorded did not pass: "+rec.Verdict)
		default:
			return nil
		}
	}
	if len(why) > 0 {
		return fmt.Errorf("%s", strings.Join(why, "; "))
	}
	return fmt.Errorf("the pull request records no review of %s. It was opened or pushed without harness/safe-push, so nothing read its code against the design", short(head))
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// Asked is one answer kept: the tree that was read, and what was said of it.
type Asked struct {
	Tree     string   `json:"tree"`
	Verdict  string   `json:"verdict"`
	Findings []string `json:"findings,omitempty"`
}

// askedPath is where a repository keeps its answers: in git's own directory,
// shared by every worktree, and never committed.
func askedPath(root string) string {
	out, err := git(root, "rev-parse", "--git-common-dir")
	if err != nil {
		return ""
	}
	dir := strings.TrimSpace(out)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return filepath.Join(dir, "harness-reviews.jsonl")
}

// refusedBefore are the earlier answers that refused this same tree.
func refusedBefore(path, tree string) []Asked {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []Asked
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var a Asked
		if json.Unmarshal(sc.Bytes(), &a) == nil && a.Tree == tree && a.Verdict == "refused" {
			out = append(out, a)
		}
	}
	return out
}

// remember keeps an answer. A repository that cannot be written to has its
// review all the same.
func remember(path string, a Asked) {
	if path == "" || a.Tree == "" {
		return
	}
	b, err := json.Marshal(a)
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
