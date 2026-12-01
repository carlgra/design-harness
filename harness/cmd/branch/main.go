// Command branch says whether a name is one a change branch may have in this
// repository: feat/<what> or fix/<what>, or, where the design's frontmatter
// sets `branches:`, a name the whole of which matches that regular
// expression.
//
//	go -C harness run ./cmd/branch feat/a-fourth-line   # exits 0 when it is, 1 when it is not
//	go -C harness run ./cmd/branch -form                # print what a change branch is called here
//	go -C harness run ./cmd/branch -protected release/2 # exits 0 when the design protects it, 1 when it does not
//
// A branch the design lists under `protected:` is merged into and never
// pushed to, so it is never a change branch, whatever `branches:` says.
//
// safe-push runs it on the branch it is asked to push, and on each name it
// would move stray work to. The scripts are shell and match nothing
// themselves.
package main

import (
	"flag"
	"fmt"
	"os"

	"harness/internal/convention"
	"harness/internal/design"
)

func main() {
	rootFlag := flag.String("root", "", "repository root (default: walk up from the working directory to the first directory holding design/DESIGN.md)")
	formFlag := flag.Bool("form", false, "print what a change branch is called here, and check nothing")
	protectedFlag := flag.String("protected", "", "say whether the design lists this branch under protected:, and check nothing else")
	flag.Parse()
	design.ForgetGitEnv()

	root, err := design.FindRoot(*rootFlag)
	if err != nil {
		fatal(err)
	}
	repo, err := design.Load(root)
	if err != nil {
		fatal(err)
	}
	if *protectedFlag != "" {
		if !repo.Design.Protects(*protectedFlag) {
			os.Exit(1)
		}
		return
	}
	rule, err := convention.Branches(root)
	if err != nil {
		fatal(err)
	}
	if *formFlag {
		fmt.Println(rule.Form())
		return
	}
	if flag.NArg() != 1 {
		fatal(fmt.Errorf("usage: branch NAME | branch -form"))
	}
	if name := flag.Arg(0); repo.Design.Protects(name) {
		fmt.Fprintf(os.Stderr, "harness: %s is a branch the design protects: it is merged into, and no change is made on it\n", name)
		os.Exit(1)
	} else if !rule.Matches(name) {
		fmt.Fprintf(os.Stderr, "harness: %s is not a change branch's name here: a change branch is named %s\n", name, rule.Form())
		os.Exit(1)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "harness: "+err.Error())
	os.Exit(2)
}
