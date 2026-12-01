package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"harness/internal/design"
)

// A CHANGE ALTERS THE DESIGN OR THE CODE, AND NEVER BOTH. The design is what
// people have approved, and code is held to it. A change that rewrites a rule
// beside the code that needed it rewritten has approved itself, so it is
// refused: the change to the design is proposed on its own, a person approves
// it, and the code follows.
//
// What counts as the design is the text of design/DESIGN.md and of each
// spine, and every key of their frontmatter but the lists that account for
// the code: files: and tests:, the design's own and each area's. Those say
// where the code is and which tests exist, and they change with it.

// essence is a design document with its accounting taken out: what is left
// is what a person approved. A document whose frontmatter cannot be read is
// compared whole.
func essence(doc string) string {
	doc = strings.ReplaceAll(doc, "\r\n", "\n")
	if !strings.HasPrefix(doc, "---\n") {
		return doc
	}
	end := strings.Index(doc[4:], "\n---\n")
	if end < 0 {
		return doc
	}
	front, body := doc[4:4+end+1], doc[4+end+5:]
	var keys map[string]any
	if err := yaml.Unmarshal([]byte(front), &keys); err != nil {
		return doc
	}
	delete(keys, "files")
	delete(keys, "tests")
	if areas, ok := keys["spines"].([]any); ok {
		for _, a := range areas {
			if area, ok := a.(map[string]any); ok {
				delete(area, "files")
				delete(area, "tests")
			}
		}
	}
	rest, err := yaml.Marshal(keys)
	if err != nil {
		return doc
	}
	return string(rest) + "\n---\n" + body
}

// isDesignDoc reports whether a path is the design or a spine.
func isDesignDoc(p string) bool {
	return p == design.DocPath || (strings.HasPrefix(p, design.SpinesDir+"/") && strings.HasSuffix(p, ".md"))
}

// changedSince are the paths that differ between a commit and the working
// tree, with the files git does not yet track.
func changedSince(root, commit string) []string {
	seen := map[string]bool{}
	var out []string
	for _, args := range [][]string{{"diff", "--name-only", "-z", commit}, {"ls-files", "--others", "--exclude-standard", "-z"}} {
		b, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
		if err != nil {
			continue
		}
		for _, p := range strings.Split(string(b), "\x00") {
			if p != "" && !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out
}

// changedDesign reports whether the working tree's design differs from the
// last commit's, or the last commit altered it: all that can be told of a
// change in a clone without the commit it branched from.
func changedDesign(root string) bool {
	for _, args := range [][]string{
		{"status", "--porcelain", "--", design.DocPath, design.SpinesDir},
		{"diff", "--name-only", "HEAD^", "HEAD", "--", design.DocPath, design.SpinesDir},
	} {
		out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
		if err == nil && strings.TrimSpace(string(out)) != "" {
			return true
		}
	}
	return false
}

// checkSeparate refuses a change that alters the design together with code
// the design accounts for. It compares with the commit the branch left the
// default branch at, as a list of known breaches is compared. A repository
// with no such commit, or with no design there yet, as when the method is
// being adopted, has nothing approved to be held to.
func checkSeparate(repo *design.Repo, res *Result) {
	base := baseOf(repo.Root)
	if base == "" {
		// Where there is somewhere this is pushed to and the commit it
		// branched from is not in this clone, what was approved cannot be
		// read, and that is refused, not passed.
		if hasRemote(repo.Root) && changedDesign(repo.Root) {
			res.fail("the design cannot be compared with the default branch: the commit this change branched from is not in this clone, so a change to the design beside code would go unseen. Fetch the whole history (in CI, a checkout with fetch-depth: 0), or set HARNESS_BASE to the default branch")
		}
		return
	}
	at := func(p string) (string, bool) {
		b, err := exec.Command("git", "-C", repo.Root, "show", base+":"+p).Output()
		return string(b), err == nil
	}
	if _, there := at(design.DocPath); !there {
		return
	}
	var docs, code []string
	for _, p := range changedSince(repo.Root, base) {
		if isDesignDoc(p) {
			was, _ := at(p)
			now, _ := os.ReadFile(filepath.Join(repo.Root, filepath.FromSlash(p)))
			if essence(was) != essence(string(now)) {
				docs = append(docs, p)
			}
			continue
		}
		if design.Claimed(repo.Design.Files, p) || len(repo.AreasOf(p)) > 0 {
			code = append(code, p)
		}
	}
	if len(docs) == 0 || len(code) == 0 {
		return
	}
	shown := code
	more := ""
	if len(shown) > 5 {
		more = fmt.Sprintf(", and %d more", len(shown)-5)
		shown = shown[:5]
	}
	res.fail("this change alters the design (%s) and code the design accounts for (%s%s). A change is one or the other: propose the change to the design in a pull request of its own, for a person to approve, and bring the code once it is merged. Only files: and tests: in a design's frontmatter may change with code",
		strings.Join(docs, ", "), strings.Join(shown, ", "), more)
}
