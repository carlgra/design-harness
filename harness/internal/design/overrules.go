package design

import (
	"regexp"
	"strings"
)

var (
	overruledHead = regexp.MustCompile(`(?i)^#{1,6}\s+(?:the\s+)?overruled\b`)
	overruledItem = regexp.MustCompile(`^\s*[-*]\s+((?:[A-Za-z0-9._-]+/)?(?:INV|ADR)-\d+)\s*(?:\x60([^\x60]+)\x60|(\S+\.\S+))?\s*(?::|—|–|-)\s*(.+)$`)
)

// Overrule is one finding of the review that a change's note lets stand: a
// rule, the file where it is given, and the reason.
type Overrule struct{ ID, Path, Reason string }

// Overrules reads the section Overruled of a design note. An item with no
// reason overrules nothing. The review reads them to let a finding stand, and
// the checker counts them, so that how often the review is overruled is seen.
func Overrules(note string) []Overrule {
	var out []Overrule
	in := false
	for _, line := range strings.Split(note, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			in = overruledHead.MatchString(strings.TrimSpace(line))
			continue
		}
		if !in {
			continue
		}
		if m := overruledItem.FindStringSubmatch(line); m != nil && strings.TrimSpace(m[4]) != "" {
			out = append(out, Overrule{ID: m[1], Path: m[2] + m[3], Reason: strings.TrimSpace(m[4])})
		}
	}
	return out
}
