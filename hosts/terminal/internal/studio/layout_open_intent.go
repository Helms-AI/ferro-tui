package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	layoutPickerStart = regexp.MustCompile(`(?i)^(?:please\s+)?show\s+my\s+layouts(?:\s+|:|$)`)
	layoutOpenStart   = regexp.MustCompile(`(?i)^(?:please\s+)?open\s+(?:saved\s+)?layout(?:\s+|:|$)`)
	errOpenLayout     = errors.New("Try “Open layout Morning Review” or “Show my layouts”")
)

// A literal /load name may contain punctuation or words that would be
// ambiguous in a conversational request. An empty success opens the picker.
func parseLayoutOpen(text string) (name string, matched bool, err error) {
	text = strings.TrimSpace(text)
	if command, rest, _ := strings.Cut(text, " "); command == "/load" {
		name = strings.TrimSpace(rest)
		if name != "" && (!validLayoutName(name) || clean(text) != text) {
			return "", true, errOpenLayout
		}
		return name, true, nil
	}
	text = strings.TrimSuffix(text, ".")
	if prefix := layoutPickerStart.FindString(text); prefix != "" {
		if prefix != text || strings.HasSuffix(prefix, ":") || clean(text) != text {
			return "", true, errOpenLayout
		}
		return "", true, nil
	}
	prefix := layoutOpenStart.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	name = strings.TrimSpace(text[len(prefix):])
	if strings.HasSuffix(prefix, ":") || clean(text) != text || !validLayoutName(name) || layoutSaveClause.MatchString(name) {
		return "", true, errOpenLayout
	}
	return name, true, nil
}
