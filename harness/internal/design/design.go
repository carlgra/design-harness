// Package design reads a repository's design, design/DESIGN.md and the spine
// of each area it defines, and walks the repository for the files the design
// must account for.
//
// The document is current state: what the repository is for, how it works,
// what must always hold, every decision in force with its reason and what was
// rejected, and which files realise it. Its frontmatter is the
// small part a machine reads: the globs the code lives under, the tests that
// must exist, the repository's own gate, and the checks of its rules.
package design

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Design is the frontmatter of design/DESIGN.md.
type Design struct {
	// Files are the globs the repository's code lives under. Every source
	// file must match one; a file that matches none is unaccounted for.
	Files []string `yaml:"files"`
	// Tests are names that must appear in a test file under Files: each walks
	// a path a fault would travel.
	Tests []string `yaml:"tests"`
	// Validate is the repository's own gate, a command run from the root
	// after the checks pass. Optional.
	Validate string `yaml:"validate"`
	// Commits is the convention a commit's subject follows here; the only
	// one is "conventional". Empty binds nothing.
	Commits string `yaml:"commits"`
	// Branches is a regular expression the whole of a change branch's name
	// must match for safe-push to push it. Empty is feat/<what> or
	// fix/<what>.
	Branches string `yaml:"branches"`
	// Protection asks for the server's protection of the default branch to
	// be read before every push; the only value is "required". Empty reads
	// nothing.
	Protection string `yaml:"protection"`
	// Notes was what a note of a change had to carry. No repository keeps
	// notes; the key is read, so that a design that still has it parses,
	// and ignored.
	Notes Notes `yaml:"notes"`
	// Repos are the repositories nested under this one, which is then a
	// root: the map. sync reads it, and the checker holds the disk to it.
	Repos []RepoEntry `yaml:"repos"`
	// Serves was how a repository named the test for each interface
	// definition it served, when the harness had rules of its own for
	// those. It is read, so that a design that still has it parses, and
	// the checker says it is not used.
	Serves []Served `yaml:"serves"`
	// Spines are the areas this design divides the code into, each with the
	// globs it lives under. An area's own rules are in its spine,
	// design/spines/<name>.md, so that whoever changes one area reads this
	// document and that one, and none of the others.
	Spines []Area `yaml:"spines"`
	// Rules are the checks a person has given an invariant or a decision of
	// this document, by its id: what the checker runs to hold the code to it.
	Rules []Rule `yaml:"rules"`
	// Size is a number of lines the repository sets itself, above which the
	// checker says a document, this one or a spine, is over it. Zero is no
	// size: the method has none of its own.
	Size int `yaml:"size"`
	// Replaces are the documents this design took its rules from. Each is to
	// be retired once the design holds what it said; the checker names every
	// one still there.
	Replaces []string `yaml:"replaces"`
	// Review says what becomes of the review of a change against this
	// design: "required", the push is refused where the change breaks a
	// rule; "advice", it is said and nothing is refused; "off", no session
	// is run. Empty is required.
	Review string `yaml:"review"`
	// Protected are the branches, beside the default branch, that are
	// merged into and never pushed to: names, or patterns in which * stands
	// for any run of characters. A change headed for one is held to it.
	Protected []string `yaml:"protected"`
	// Coldread says what becomes of the cold read of a change to this
	// design or a spine: "required", the push is refused where a session
	// with no memory cannot explain the repository from the changed
	// document; "advice", it is said and nothing is refused; "off", no
	// session is run. Empty is required.
	Coldread string `yaml:"coldread"`
}

// Protects reports whether the design lists a branch as protected, by name
// or by a pattern in which * stands for any run of characters.
func (d Design) Protects(branch string) bool {
	for _, p := range d.Protected {
		parts := strings.Split(strings.TrimSpace(p), "*")
		for i := range parts {
			parts[i] = regexp.QuoteMeta(parts[i])
		}
		if p != "" && regexp.MustCompile("^"+strings.Join(parts, ".*")+"$").MatchString(branch) {
			return true
		}
	}
	return false
}

// ColdRead is what the design says of the cold read of a changed design:
// required, advice or off. Anything else is taken for required, so that a
// misspelling never switches it off.
func (d Design) ColdRead() string {
	switch strings.ToLower(strings.TrimSpace(d.Coldread)) {
	case "off":
		return "off"
	case "advice":
		return "advice"
	}
	return "required"
}

// Reviewed is what the design says of the review of a change: required,
// advice or off. Anything else it says is taken for required, so that a
// misspelling never switches the review off.
func (d Design) Reviewed() string {
	switch strings.ToLower(strings.TrimSpace(d.Review)) {
	case "off":
		return "off"
	case "advice":
		return "advice"
	}
	return "required"
}

var (
	// A decision is defined by a heading that opens with its id.
	adrDef = regexp.MustCompile(`^#{1,6}\s+(ADR-\d+)\b`)
	// An invariant is defined by a list item or a heading that opens with
	// its id, bold or not, and then a dash or a colon before the rule. A
	// list item that merely begins with an id, "- INV-007 holds here too",
	// cites it.
	invDef = regexp.MustCompile(`^\s*(?:[-*]|#{1,6})\s+\*{0,2}(INV-\d+)\*{0,2}\s*(?:—|–|-|:)`)
)

// Definitions are the ids a document's body defines, each with how many
// times. Nothing inside a code fence counts.
func Definitions(body string) map[string]int {
	defined := map[string]int{}
	for _, d := range Stated(body) {
		defined[d.ID]++
	}
	return defined
}

// Statement is one rule a document defines: an invariant or a decision, with
// the whole of what the document says where it defines it. For an invariant
// that is its list item; for a decision, its heading.
type Statement struct {
	ID   string
	Line int // the line of the body it is defined on, from 1
	Text string
}

// Stated are the rules a document's body defines, in the order it defines
// them.
func Stated(body string) []Statement {
	var out []Statement
	fenced := false
	open := -1 // the invariant whose item is still being read
	for i, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			open = -1
			continue
		}
		if fenced {
			continue
		}
		if m := adrDef.FindStringSubmatch(line); m != nil {
			out = append(out, Statement{ID: m[1], Line: i + 1, Text: line})
			open = -1
			continue
		}
		if m := invDef.FindStringSubmatch(line); m != nil {
			out = append(out, Statement{ID: m[1], Line: i + 1, Text: line})
			open = len(out) - 1
			continue
		}
		// An item runs on through its indented lines and ends at a blank
		// line, a heading or the next item.
		t := strings.TrimSpace(line)
		if open >= 0 && t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "- ") && !strings.HasPrefix(t, "* ") && !strings.HasPrefix(t, "|") {
			out[open].Text += "\n" + line
			continue
		}
		open = -1
	}
	return out
}

// Rule is one check of a rule the document states: the id of the invariant or
// decision it holds the code to, where it looks, and exactly one of a pattern
// no line may match, a pattern every file must hold, paths no file may be
// at, or a command.
type Rule struct {
	// ID is the invariant or decision checked, as this document defines it.
	ID string `yaml:"id"`
	// Files are the globs read; none is everything the document accounts
	// for. Except are globs left out of them.
	Files  []string `yaml:"files"`
	Except []string `yaml:"except"`
	// Forbid is a regular expression: a line that matches it is a breach.
	Forbid string `yaml:"forbid"`
	// Require is a regular expression: a file with no line that matches it
	// is a breach.
	Require string `yaml:"require"`
	// Absent are globs no file may be under: a file that is, is a breach.
	Absent []string `yaml:"absent"`
	// Run is a command, run from the repository's root: each line it prints
	// is a breach.
	Run string `yaml:"run"`
	// From is the day the rule starts to refuse. Before it, what the rule
	// finds is reported and nothing is refused. Empty refuses now.
	From string `yaml:"from"`
}

// Area is one part of the code the design sets apart, by name and by the
// globs it lives under.
type Area struct {
	Name  string   `yaml:"name"`
	Files []string `yaml:"files"`
}

// SpinesDir is where the spines live, relative to a root.
const SpinesDir = "design/spines"

// SpinePath is where the spine of the area called name lives, relative to a
// root.
func SpinePath(name string) string { return SpinesDir + "/" + name + ".md" }

// Spine is the design of one area: the document at design/spines/<name>.md.
// The area's name and globs are the design's; the rules are the spine's.
type Spine struct {
	Name  string
	Path  string   // relative to the root
	Files []string // the area's globs, as the design gives them
	// Tests are names that must appear in a test file under Files.
	Tests []string
	// Rules are the checks of the spine's own rules, read within the area.
	Rules []Rule
	// Replaces are the documents the spine took its rules from.
	Replaces []string
	Body     string // the document after its frontmatter
	Doc      string // the whole document, as a session is handed it
	// Err is why the document could not be read; nil when it was.
	Err error
}

// spineHead is the frontmatter of a spine.
type spineHead struct {
	Tests []string `yaml:"tests"`
	Rules []Rule   `yaml:"rules"`
	// Replaces are the documents this spine took its rules from.
	Replaces []string `yaml:"replaces"`
}

// loadSpines reads the spine of every area the design defines, and records
// every document under design/spines/ that belongs to no area.
func (r *Repo) loadSpines() {
	listed := map[string]bool{}
	for _, a := range r.Design.Spines {
		sp := Spine{Name: a.Name, Path: SpinePath(a.Name), Files: a.Files}
		listed[a.Name+".md"] = true
		b, err := os.ReadFile(filepath.Join(r.Root, filepath.FromSlash(sp.Path)))
		if err != nil {
			sp.Err = errors.New("no such file")
		} else if fm, err := ParseFrontmatter(string(b)); err != nil {
			sp.Err = err
		} else {
			var h spineHead
			if err := yaml.Unmarshal([]byte(fm.YAML), &h); err != nil {
				sp.Err = fmt.Errorf("frontmatter: %w", err)
			}
			sp.Tests, sp.Rules, sp.Replaces, sp.Body, sp.Doc = h.Tests, h.Rules, h.Replaces, fm.Body, string(b)
		}
		r.Spines = append(r.Spines, sp)
	}
	entries, _ := os.ReadDir(filepath.Join(r.Root, filepath.FromSlash(SpinesDir)))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") && !listed[e.Name()] {
			r.StraySpines = append(r.StraySpines, SpinesDir+"/"+e.Name())
		}
	}
}

// AreasOf are the names of the areas whose globs account for f.
func (r *Repo) AreasOf(f string) []string {
	var names []string
	for _, a := range r.Design.Spines {
		if Claimed(a.Files, f) {
			names = append(names, a.Name)
		}
	}
	return names
}

// Spine is the spine of the area called name, nil when the design defines no
// such area.
func (r *Repo) Spine(name string) *Spine {
	for i := range r.Spines {
		if r.Spines[i].Name == name {
			return &r.Spines[i]
		}
	}
	return nil
}

// Served is one item of the retired serves: key.
type Served struct {
	Name string `yaml:"name"`
	Test string `yaml:"test"`
}

// RepoEntry is one repository nested under a root.
type RepoEntry struct {
	// Path is where it is checked out, relative to the root.
	Path string `yaml:"path"`
	// Kind says what it is, in the root's own words: service, platform. The
	// harness gives it no meaning.
	Kind string `yaml:"kind"`
	// Remote is where it is cloned from. Empty means it is local only.
	Remote string `yaml:"remote"`
	// Status is "planned" for one that is decided and does not exist yet.
	Status string `yaml:"status"`
}

// Notes is the retired notes: key.
type Notes struct {
	From     string   `yaml:"from"`
	Sections []string `yaml:"sections"`
}

// Repo is everything a harness command knows about one repository.
type Repo struct {
	Root   string // absolute path
	Name   string // the repository's name: its origin remote's, else the directory's
	Design Design
	Body   string // the document after its frontmatter

	// Spines are the spines of the areas the design defines, in its order;
	// StraySpines are documents under design/spines/ that no area names.
	Spines      []Spine
	StraySpines []string

	// NestedRepos are directories, relative to Root, that hold their own .git.
	// Commands record their names and never descend into them.
	NestedRepos []string
	// Files are every regular file, relative to Root, outside .git, design/
	// and nested repositories. These are what Design.Files must account for.
	Files []string
	// Dirs are every directory walked, relative to Root.
	Dirs []string
}

// Parent is the root a nested repository sits under: the nearest directory
// above it that holds a design and a harness.
type Parent struct {
	Root   string // absolute path
	Name   string
	Design Design
	Body   string
	Doc    string // the whole document, as a session is handed it
	// Path is the nested repository's path relative to the root, and Up the
	// way back: "billing" and "..", or "services/billing" and "../..".
	Path string
	Up   string
}

// FindParent finds the root a repository is nested under, or nil when it
// stands alone. A root is a directory above it that holds both a design and
// the harness's Go module; the nearest one is the root.
func FindParent(root string) (*Parent, error) {
	for dir := filepath.Dir(root); ; dir = filepath.Dir(dir) {
		if IsRoot(dir) {
			if _, err := os.Stat(filepath.Join(dir, "harness", "go.mod")); err == nil {
				b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(DocPath)))
				if err != nil {
					return nil, err
				}
				fm, err := ParseFrontmatter(string(b))
				if err != nil {
					return nil, fmt.Errorf("%s: %w", filepath.Join(dir, DocPath), err)
				}
				p := &Parent{Root: dir, Name: NameOf(dir), Body: fm.Body, Doc: string(b), Path: Rel(dir, root)}
				if err := yaml.Unmarshal([]byte(fm.YAML), &p.Design); err != nil {
					return nil, fmt.Errorf("%s: frontmatter: %w", filepath.Join(dir, DocPath), err)
				}
				p.Up = strings.TrimSuffix(strings.Repeat("../", strings.Count(p.Path, "/")+1), "/")
				return p, nil
			}
		}
		if filepath.Dir(dir) == dir {
			return nil, nil
		}
	}
}

// DocPath is where the design lives, relative to a root.
const DocPath = "design/DESIGN.md"

// Load reads the design and walks the repository.
func Load(root string) (*Repo, error) {
	r := &Repo{Root: root, Name: NameOf(root)}
	fm, err := ReadFrontmatterFile(filepath.Join(root, filepath.FromSlash(DocPath)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", DocPath, err)
	}
	if err := yaml.Unmarshal([]byte(fm.YAML), &r.Design); err != nil {
		return nil, fmt.Errorf("%s: frontmatter: %w", DocPath, err)
	}
	r.Body = fm.Body
	r.loadSpines()
	if err := r.walk(); err != nil {
		return nil, err
	}
	return r, nil
}

// Walk walks a repository that may have no design yet: the files a design
// would have to account for. The reverse-engineering survey starts here.
func Walk(root string) (*Repo, error) {
	r := &Repo{Root: root, Name: NameOf(root)}
	if err := r.walk(); err != nil {
		return nil, err
	}
	return r, nil
}

// walk records every file and directory a command must account for. It
// skips .git, other worktrees of this repository, and stops at the boundary
// of any nested repository. In a git repository the files are git's view:
// tracked, plus untracked and not ignored.
func (r *Repo) walk() error {
	err := filepath.WalkDir(r.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == r.Root {
			return nil
		}
		relp := Rel(r.Root, path)
		if d.IsDir() {
			if d.Name() == ".git" || IsWorktree(path) {
				return filepath.SkipDir
			}
			r.Dirs = append(r.Dirs, relp)
			if IsRepo(path) {
				r.NestedRepos = append(r.NestedRepos, relp)
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(relp, "design/") {
			return nil
		}
		r.Files = append(r.Files, relp)
		return nil
	})
	if err != nil || !IsRepo(r.Root) {
		return err
	}
	return r.walkGit()
}

func (r *Repo) walkGit() error {
	cmd := exec.Command("git", "-C", r.Root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("git ls-files: %w", err)
	}
	nested := func(p string) bool {
		for _, n := range r.NestedRepos {
			if p == n || strings.HasPrefix(p, n+"/") {
				return true
			}
		}
		return false
	}
	r.Files = r.Files[:0]
	dirs := map[string]bool{}
	for _, p := range strings.Split(string(out), "\x00") {
		if p == "" || strings.HasSuffix(p, "/") || strings.HasPrefix(p, "design/") || nested(p) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(r.Root, filepath.FromSlash(p))); err != nil {
			continue
		}
		r.Files = append(r.Files, p)
		for d := filepath.Dir(p); d != "." && d != "/"; d = filepath.Dir(d) {
			dirs[d] = true
		}
	}
	r.Dirs = r.Dirs[:0]
	for d := range dirs {
		r.Dirs = append(r.Dirs, d)
	}
	r.Dirs = append(r.Dirs, r.NestedRepos...)
	sort.Strings(r.Dirs)
	sort.Strings(r.Files)
	return nil
}

// NameOf is a repository's name: the last element of its origin remote,
// without .git, so that a worktree checked out under another directory name
// is still the repository it is. A directory with no origin is named for
// itself.
func NameOf(root string) string {
	if !IsRepo(root) {
		return filepath.Base(root)
	}
	out, err := exec.Command("git", "-C", root, "remote", "get-url", "origin").Output()
	if url := strings.TrimSpace(string(out)); err == nil && url != "" {
		url = strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git")
		if i := strings.LastIndexAny(url, "/:"); i >= 0 {
			url = url[i+1:]
		}
		if url != "" {
			return url
		}
	}
	return filepath.Base(root)
}

// --- the repository root ---

// FindRoot resolves the repository root: an explicit one as given, otherwise
// the working directory or the nearest parent holding design/DESIGN.md. The
// working directory is the shell's $PWD when set, since `go -C harness` moves
// the process into the harness while $PWD still names the directory the
// command was typed in.
func FindRoot(explicit string) (string, error) {
	dir := WorkingDir()
	if explicit != "" {
		abs, err := Abs(explicit)
		if err != nil {
			return "", err
		}
		if !IsRoot(abs) {
			return "", fmt.Errorf("%s is not a repository root (no %s)", abs, DocPath)
		}
		return abs, nil
	}
	for {
		if IsRoot(dir) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no repository root found: no parent directory holds " + DocPath)
		}
		dir = parent
	}
}

// FindProject resolves the root of a repository that may have no design yet:
// an explicit one as given, otherwise the git repository the command was
// typed in.
func FindProject(explicit string) (string, error) {
	if explicit != "" {
		abs, err := Abs(explicit)
		if err != nil {
			return "", err
		}
		if !IsDir(abs) {
			return "", fmt.Errorf("%s is not a directory", abs)
		}
		return abs, nil
	}
	out, err := exec.Command("git", "-C", WorkingDir(), "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", errors.New("not in a git repository: name the project with -root")
	}
	return strings.TrimSpace(string(out)), nil
}

// Abs is p as an absolute path, read against the directory the command was
// typed in.
func Abs(p string) (string, error) {
	if !filepath.IsAbs(p) {
		p = filepath.Join(WorkingDir(), p)
	}
	return filepath.Clean(p), nil
}

// IsRoot reports whether dir holds the design document.
func IsRoot(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(DocPath)))
	return err == nil
}

// FindHarness returns the one harness for the repository at root: root's own
// harness/ if it holds the Go module, else the nearest ancestor's, so that
// several repositories nested under one root can share the root's. A link is
// not a harness, whatever it resolves to.
func FindHarness(root string) (string, error) {
	for dir := root; ; dir = filepath.Dir(dir) {
		h := filepath.Join(dir, "harness")
		if fi, err := os.Lstat(h); err == nil && fi.Mode()&os.ModeSymlink == 0 {
			if _, err := os.Stat(filepath.Join(h, "go.mod")); err == nil {
				return h, nil
			}
		}
		if filepath.Dir(dir) == dir {
			return "", fmt.Errorf("no harness found in %s or above it", root)
		}
	}
}

// WorkingDir is the directory the command was run from: $PWD when the shell
// set it and it exists, otherwise the process's own.
func WorkingDir() string {
	if pwd := os.Getenv("PWD"); filepath.IsAbs(pwd) && IsDir(pwd) {
		return pwd
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

var gitLocalEnv = []string{
	"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_CONFIG", "GIT_CONFIG_PARAMETERS",
	"GIT_CONFIG_COUNT", "GIT_OBJECT_DIRECTORY", "GIT_DIR", "GIT_WORK_TREE",
	"GIT_IMPLICIT_WORK_TREE", "GIT_GRAFT_FILE", "GIT_INDEX_FILE",
	"GIT_NO_REPLACE_OBJECTS", "GIT_REPLACE_REF_BASE", "GIT_PREFIX",
	"GIT_SHALLOW_FILE", "GIT_COMMON_DIR",
}

// ForgetGitEnv drops the repository git handed this process, so that every
// git a command runs finds its repository from the directory it is given. A
// hook runs with GIT_DIR set, and from a linked worktree that names the outer
// repository for every nested one.
func ForgetGitEnv() {
	for _, k := range gitLocalEnv {
		os.Unsetenv(k)
	}
}

// IsRepo reports whether dir holds its own .git.
func IsRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// IsWorktree reports whether dir is a linked git worktree: another checkout
// of a repository, never a repository of its own.
func IsWorktree(dir string) bool {
	b, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		return false
	}
	line := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(b)), "gitdir:"))
	return strings.Contains(filepath.ToSlash(line), "/.git/worktrees/")
}

// IsDir reports whether p exists and is a directory.
func IsDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// --- marks left for a person ---

// Unfinished is the mark a skeleton and a draft leave where a person has
// still to write or confirm something.
const Unfinished = "TODO(design)"

var inlineCode = regexp.MustCompile("`[^`\\n]*`")

// SkeletonMark is the line a skeleton carries and a design does not: the
// document is still as the harness wrote it, every section a question.
const SkeletonMark = "<!-- design:skeleton -->"

// IsSkeleton reports whether a document, a design or a spine, is still a
// skeleton: it carries the mark on a line of its own. The mark spoken of in
// a sentence, as a design of the harness itself speaks of it, is not one.
func IsSkeleton(doc string) bool {
	for _, line := range strings.Split(doc, "\n") {
		if strings.TrimSpace(line) == SkeletonMark {
			return true
		}
	}
	return false
}

// Marks counts the marks left for a person in a document: in its body, not
// its frontmatter, and not a mark written as code, between backticks, which
// is the mark being spoken of and not one left. Every command counts with
// this, so that two of them never give two numbers for one document.
func Marks(doc string) int {
	if fm, err := ParseFrontmatter(doc); err == nil {
		doc = fm.Body
	}
	return strings.Count(inlineCode.ReplaceAllString(doc, ""), Unfinished)
}

// --- frontmatter ---

// Frontmatter is a markdown file split into its leading YAML and the rest.
type Frontmatter struct {
	YAML string
	Body string
}

// ReadFrontmatterFile reads and splits one file.
func ReadFrontmatterFile(path string) (Frontmatter, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Frontmatter{}, err
	}
	return ParseFrontmatter(string(b))
}

// ParseFrontmatter splits a document into its leading YAML block and the body.
func ParseFrontmatter(s string) (Frontmatter, error) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return Frontmatter{}, errors.New("missing frontmatter: the file must start with ---")
	}
	rest := s[len("---\n"):]
	if i := strings.Index(rest, "\n---\n"); i >= 0 {
		return Frontmatter{YAML: rest[:i], Body: rest[i+len("\n---\n"):]}, nil
	}
	if strings.HasSuffix(rest, "\n---") {
		return Frontmatter{YAML: strings.TrimSuffix(rest, "\n---"), Body: ""}, nil
	}
	return Frontmatter{}, errors.New("unterminated frontmatter: no closing ---")
}

// Rel returns p relative to root with forward slashes.
func Rel(root, p string) string {
	r, err := filepath.Rel(root, p)
	if err != nil {
		return filepath.ToSlash(p)
	}
	return filepath.ToSlash(r)
}

// --- globs ---

// Exempt are root files that are part of how a repository works rather than
// its code, and so need no entry in the design.
var Exempt = map[string]bool{
	"README.md":      true,
	"CLAUDE.md":      true,
	"AGENTS.md":      true,
	".gitignore":     true,
	".gitattributes": true,
	"LICENSE":        true,
	"LICENSE.md":     true,
	"LICENSE.txt":    true,
}

// Claimed reports whether any of the globs accounts for f.
func Claimed(globs []string, f string) bool {
	for _, g := range globs {
		if MatchGlob(g, f) {
			return true
		}
	}
	return false
}

// MatchGlob matches a path against a glob, segment by segment: within a
// segment path.Match semantics, in which * does not cross a /, and a segment
// that is ** stands for any number of directories, none included. A trailing
// /** is everything under the directory, and the directory itself.
func MatchGlob(g, f string) bool {
	if strings.HasSuffix(g, "/**") && f == strings.TrimSuffix(g, "/**") {
		return true
	}
	return matchSegments(strings.Split(g, "/"), strings.Split(f, "/"))
}

func matchSegments(g, f []string) bool {
	for len(g) > 0 {
		if g[0] == "**" {
			if len(g) == 1 {
				return len(f) > 0
			}
			for i := 0; i <= len(f); i++ {
				if matchSegments(g[1:], f[i:]) {
					return true
				}
			}
			return false
		}
		if len(f) == 0 {
			return false
		}
		if ok, _ := filepath.Match(g[0], f[0]); !ok {
			return false
		}
		g, f = g[1:], f[1:]
	}
	return len(f) == 0
}

// IsTestFile recognises the test-file conventions of Go, Python, Rust's
// tests directory and the JavaScript runners.
func IsTestFile(f string) bool {
	b := filepath.Base(f)
	switch {
	case strings.HasSuffix(b, "_test.go"):
		return true
	case strings.HasSuffix(b, "_test.py"), strings.HasPrefix(b, "test_") && strings.HasSuffix(b, ".py"):
		return true
	case strings.Contains(b, ".test."), strings.Contains(b, ".spec."):
		return true
	case strings.HasSuffix(b, "_test.rs"), strings.HasSuffix(b, "Test.java"), strings.HasSuffix(b, "Test.kt"), strings.HasSuffix(b, "_spec.rb"), strings.HasSuffix(b, "_test.rb"):
		return true
	}
	return false
}
