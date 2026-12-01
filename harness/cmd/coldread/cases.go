package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"harness/internal/session"
)

// How often the cold read is wrong is measured, not supposed. Under the
// harness's coldread/cases is one directory to a case: DESIGN.md, a small
// design, and expect, which says what a cold read must make of it, PASS or
// FAIL. The cases come in pairs: a design a stranger can explain, and the
// same design with one thing a reader needs taken out, contradicted or left
// to a word that says nothing.
//
// `coldread -cases` puts the comprehension question to a session for each
// case, several times, and writes how it did to coldread/cases.md, with a
// fingerprint of the prompt, the settings and the cases. A test fails while
// that fingerprint is not the one on disk: the prompt or the model is not
// changed without the cases being tried again.
const (
	CasesDir    = "cases"
	CasesReport = "cases.md"
)

// Case is one kept design and what the cold read must make of it.
type Case struct {
	Name string
	Doc  string
	// Clear is true where a stranger can explain the design, and it must pass.
	Clear bool
}

var expectLine = regexp.MustCompile(`^(PASS|FAIL)\s*$`)

func loadCases(dir string) ([]Case, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Case
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		c := Case{Name: e.Name()}
		doc, err := os.ReadFile(filepath.Join(dir, e.Name(), "DESIGN.md"))
		if err != nil {
			return nil, err
		}
		c.Doc = string(doc)
		b, err := os.ReadFile(filepath.Join(dir, e.Name(), "expect"))
		if err != nil {
			return nil, err
		}
		m := expectLine.FindStringSubmatch(strings.TrimSpace(string(b)))
		if m == nil {
			return nil, fmt.Errorf("%s/expect: it says PASS or FAIL, and it says %q", e.Name(), strings.TrimSpace(string(b)))
		}
		c.Clear = m[1] == "PASS"
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Answer is one asking of one case: "passed", "failed", or why no verdict
// was had.
type Answer string

func (a Answer) Right(c Case) bool {
	return (c.Clear && a == "passed") || (!c.Clear && a == "failed")
}

// tryCase asks once. Where the answer is the wrong one, the session's reply
// is written under wrong, when that is a directory, so that why it was wrong
// can be read.
func tryCase(c Case, t test, s session.Settings, r session.Runner, wrong string, n int) (a Answer) {
	reply, err := r(s.Model, compose(t, c.Doc, ""))
	defer func() {
		if wrong != "" && !a.Right(c) {
			os.WriteFile(filepath.Join(wrong, fmt.Sprintf("%s.%d.md", c.Name, n+1)), []byte(reply), 0o644)
		}
	}()
	if err != nil {
		return Answer("no answer: " + strings.SplitN(err.Error(), "\n", 2)[0])
	}
	pass, found := parseVerdict(reply, s.Verdict)
	switch {
	case !found:
		return "no verdict line"
	case pass:
		return "passed"
	}
	return "failed"
}

// fingerprint is what the kept results were made from: the comprehension
// prompt, the settings and every file of every case.
func fingerprint(dir string) (string, error) {
	h := sha256.New()
	add := func(p string) error {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		fmt.Fprintf(h, "%s\x00%d\x00", filepath.ToSlash(rel), len(b))
		h.Write(b)
		return nil
	}
	for _, name := range []string{"comprehension.md", "coldread.yaml"} {
		if err := add(filepath.Join(dir, name)); err != nil {
			return "", err
		}
	}
	var files []string
	err := filepath.WalkDir(filepath.Join(dir, CasesDir), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	for _, p := range files {
		if err := add(p); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:16], nil
}

var fingerprintLine = regexp.MustCompile(`(?m)^fingerprint: ([0-9a-f]{16})$`)

// Tally is how the cold read did: of the askings of unclear designs, how
// many failed them; of the askings of clear ones, how many passed; and how
// many cases were answered the same way every time.
type Tally struct{ Unclear, Failed, Clear, Passed, Steady int }

func tally(cases []Case, asked [][]Answer) Tally {
	var t Tally
	for i, c := range cases {
		steady := true
		for _, a := range asked[i] {
			if c.Clear {
				t.Clear++
				if a.Right(c) {
					t.Passed++
				}
			} else {
				t.Unclear++
				if a.Right(c) {
					t.Failed++
				}
			}
			if a != asked[i][0] {
				steady = false
			}
		}
		if steady {
			t.Steady++
		}
	}
	return t
}

func report(cases []Case, asked [][]Answer, s session.Settings, runs int, print, day string) string {
	t := tally(cases, asked)
	b := &strings.Builder{}
	b.WriteString("# How the cold read does on the kept cases\n\n")
	b.WriteString("<!-- Written by `go -C harness run ./cmd/coldread -cases`. Not edited by hand: a test\n     fails while the fingerprint below is not that of the prompt, the settings and the\n     cases as they stand. -->\n\n")
	fmt.Fprintf(b, "Model `%s`, %d case(s), each asked %d time(s), on %s.\n\n", s.Model, len(cases), runs, day)
	fmt.Fprintf(b, "- Designs made unclear that were failed: **%d of %d**\n", t.Failed, t.Unclear)
	fmt.Fprintf(b, "- Clear designs that passed: **%d of %d**\n", t.Passed, t.Clear)
	fmt.Fprintf(b, "- Cases answered the same way every time: **%d of %d**\n\n", t.Steady, len(cases))
	b.WriteString("| Case | Must | Right | Each asking |\n|---|---|---|---|\n")
	for i, c := range cases {
		must, right := "fail", 0
		if c.Clear {
			must = "pass"
		}
		var each []string
		for _, a := range asked[i] {
			if a.Right(c) {
				right++
			}
			each = append(each, string(a))
		}
		fmt.Fprintf(b, "| %s | %s | %d of %d | %s |\n", c.Name, must, right, len(asked[i]), strings.Join(each, "; "))
	}
	fmt.Fprintf(b, "\nfingerprint: %s\n", print)
	return b.String()
}

// tryCases is `coldread -cases`: it ends the command, 0 where every asking
// was right and 1 where one was not.
func tryCases(harness string, runs int, claude, wrong string) {
	dir := filepath.Join(harness, "coldread")
	cases, err := loadCases(filepath.Join(dir, CasesDir))
	if err != nil {
		fatal(err)
	}
	s, err := loadSettings(harness)
	if err != nil {
		fatal(err)
	}
	tests, err := loadTests(harness, "comprehension")
	if err != nil {
		fatal(err)
	}
	print, err := fingerprint(dir)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("coldread: %d case(s), each asked %d time(s), model %s\n", len(cases), runs, s.Model)
	r := session.Claude(claude, os.TempDir())
	asked := make([][]Answer, len(cases))
	var wg sync.WaitGroup
	for i := range cases {
		asked[i] = make([]Answer, runs)
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < runs; n++ {
				asked[i][n] = tryCase(cases[i], tests[0], s, r, wrong, n)
			}
		}()
	}
	wg.Wait()
	text := report(cases, asked, s, runs, print, time.Now().Format("2006-01-02"))
	if err := os.WriteFile(filepath.Join(dir, CasesReport), []byte(text), 0o644); err != nil {
		fatal(err)
	}
	fmt.Print(text)
	t := tally(cases, asked)
	if t.Failed != t.Unclear || t.Passed != t.Clear {
		os.Exit(1)
	}
}
