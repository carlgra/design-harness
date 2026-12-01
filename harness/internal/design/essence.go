package design

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// What a person approved of a design document is its text and every key of
// its frontmatter but the lists that account for the code, files: and
// tests:, its own and each area's. Those say where the code is and which
// tests exist, and they change with the code.

// Essence is a design document with its accounting taken out: what is left
// is what a person approved. A document whose frontmatter cannot be read is
// compared whole.
func Essence(doc string) string {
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
