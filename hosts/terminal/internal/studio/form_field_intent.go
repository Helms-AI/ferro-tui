package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	textFieldStart  = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+(?:a\s+)?text\s+field\b`)
	textFieldLabel  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 _-]*$`)
	textFieldClause = regexp.MustCompile(`(?i)(?:^| )(?:and|then|or|called|named)(?: |$)`)
)

// An explicit field edit stays in the builder even when it needs correction.
// Preserve the label's case and leave ID generation to the form draft.
func requestedTextField(text string) (label string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := textFieldStart.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	label = strings.TrimSpace(text[len(prefix):])
	if word, rest, ok := strings.Cut(label, " "); ok && (strings.EqualFold(word, "called") || strings.EqualFold(word, "named")) {
		label = strings.TrimSpace(rest)
	}
	if clean(text) != text || !textFieldLabel.MatchString(label) || textFieldClause.MatchString(label) {
		return "", true, errors.New("Try “Add a text field called Owner”")
	}
	return label, true, nil
}
