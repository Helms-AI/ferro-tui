package studio

import (
	"regexp"
	"strings"
)

var (
	layoutSaveStart  = regexp.MustCompile(`(?i)^(?:please\s+)?save\s+this\s+(?:workspace|layout)(?:\s+|:|$)`)
	layoutSaveClause = regexp.MustCompile(`(?i)(?:^| )(?:as|and|then|or|before|after|also)(?: |$)|\. `)
)

// An empty name on a matched request keeps corrections in the composer.
// Slash commands use the literal name instead of this conversational grammar.
func parseLayoutSave(text string) (name string, matched bool) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := layoutSaveStart.FindString(text)
	if prefix == "" {
		return "", false
	}
	keyword, rest, _ := strings.Cut(text[len(prefix):], " ")
	if strings.HasSuffix(prefix, ":") || clean(text) != text || !strings.EqualFold(keyword, "as") {
		return "", true
	}
	name = strings.TrimSpace(rest)
	if word, tail, _ := strings.Cut(name, " "); strings.EqualFold(word, "my") {
		name = strings.TrimSpace(tail)
	}
	if !validLayoutName(name) || layoutSaveClause.MatchString(name) {
		return "", true
	}
	return name, true
}
