package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// replay reviews each of the last n changes on the first-parent line of HEAD,
// one at a time as -commit does, and counts what the review made of them. It
// is how the review is tried on a repository's own history before its word is
// trusted there: a change it refuses is either a breach that was merged, or a
// false alarm, and a person reads each to say which. It refuses nothing and
// keeps nothing.
func replay(root, harness, bin string, n int) int {
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "review:", err)
		return 2
	}
	out, err := git(root, "rev-list", "--first-parent", fmt.Sprintf("-n%d", n), "HEAD")
	if err != nil {
		fmt.Fprintln(os.Stderr, "review: the history could not be read:", err)
		return 2
	}
	var passed, refused, nothing, failed int
	for _, sha := range strings.Fields(out) {
		if rev(root, sha+"^1") == "" {
			continue // where the history starts: not a change
		}
		subject, _ := git(root, "log", "-1", "--format=%s", sha)
		cmd := exec.Command(self, "-root", root, "-harness", harness, "-claude", bin, "-commit", sha)
		said, err := cmd.CombinedOutput()
		verdict := "passed"
		switch code := exitCode(err); {
		case code == 1:
			verdict = "REFUSED"
			refused++
		case code != 0:
			verdict = "not reviewed"
			failed++
		case strings.Contains(string(said), "Nothing to review"):
			verdict = "nothing to review"
			nothing++
		default:
			passed++
		}
		fmt.Printf("%s  %-17s %s\n", short(sha), verdict, strings.TrimSpace(subject))
		for _, line := range strings.Split(string(said), "\n") {
			if strings.HasPrefix(line, "FAIL  ") || (verdict == "not reviewed" && strings.HasPrefix(line, "review: ")) {
				fmt.Println("              " + line)
			}
		}
	}
	fmt.Printf("review: of the last %d change(s): %d passed, %d would have been refused, %d had nothing to review, %d could not be reviewed\n", passed+refused+nothing+failed, passed, refused, nothing, failed)
	return 0
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if e, ok := err.(*exec.ExitError); ok {
		return e.ExitCode()
	}
	return 2
}
