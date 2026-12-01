package main

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// A REPOSITORY KEEPS NO NOTES. The record of a change to a design is the
// commit message, which git keeps and the pull request shows. One kind of
// repository still has them: the contracts repository under a root, whose
// notes list who serves each new definition (contracts.go).

// ChangesDir is where a contracts repository's notes live.
const ChangesDir = "design/changes"

// Note is one note: its path relative to the repository, the date its
// name begins with ("" when it has none), and its text.
type Note struct {
	Path string
	Date string
	Body string
}

var datePrefix = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-`)

// NewNote names a note from its path and text.
func NewNote(p, body string) Note {
	n := Note{Path: p, Body: strings.ReplaceAll(body, "\r\n", "\n")}
	if m := datePrefix.FindStringSubmatch(path.Base(p)); m != nil {
		n.Date = m[1]
	}
	return n
}

// Bound reports whether the note is held to the rules, which bind from a
// date: a note written before a rule existed is never reread. A note whose
// name carries no date is held to them: it cannot show it is old.
func (n Note) Bound(from string) bool { return n.Date == "" || n.Date >= from }

// readNotes reads every .md directly under design/changes in a working tree.
func readNotes(root string) ([]Note, error) {
	dir := filepath.Join(root, filepath.FromSlash(ChangesDir))
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		notes = append(notes, NewNote(ChangesDir+"/"+e.Name(), string(b)))
	}
	sort.Slice(notes, func(i, j int) bool { return notes[i].Path < notes[j].Path })
	return notes, nil
}

var htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
