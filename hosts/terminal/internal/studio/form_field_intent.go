package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	textFieldStart   = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+(?:a\s+)?text\s+field\b`)
	toggleFieldStart = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+(?:a\s+)?toggle(?:\s+field)?\b`)
	choiceFieldStart = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+(?:a\s+)?choice\s+field\b`)
	fieldLabelPhrase = regexp.MustCompile(`^[A-Za-z](?:[A-Za-z0-9 _-]*[A-Za-z0-9])?$`)
	fieldClause      = regexp.MustCompile(`(?i)(?:^| )(?:and|then|or|called|named)(?: |$)`)
	choiceDelimiter  = regexp.MustCompile(`(?i) +with +`)
	choiceOption     = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9 _-]*[A-Za-z0-9])?$`)
)

// Keep explicit malformed edits local. Preserve label case and let the
// draft enforce field IDs, duplicate checks and schema limits.
func fieldArguments(text string, start *regexp.Regexp) (string, bool) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := start.FindString(text)
	if prefix == "" {
		return "", false
	}
	if clean(text) != text {
		return "", true
	}
	args := strings.TrimSpace(text[len(prefix):])
	if word, rest, ok := strings.Cut(args, " "); ok && (strings.EqualFold(word, "called") || strings.EqualFold(word, "named")) {
		args = strings.TrimSpace(rest)
	}
	return args, true
}

func requestedTextField(text string) (label string, matched bool, err error) {
	label, matched = fieldArguments(text, textFieldStart)
	if matched && (!fieldLabelPhrase.MatchString(label) || fieldClause.MatchString(label)) {
		return "", true, errors.New("Try “Add a text field called Owner”")
	}
	return label, matched, nil
}

func requestedToggleField(text string) (label string, matched bool, err error) {
	label, matched = fieldArguments(text, toggleFieldStart)
	if matched && (!fieldLabelPhrase.MatchString(label) || fieldClause.MatchString(label) || choiceDelimiter.MatchString(label)) {
		return "", true, errors.New("Try “Add a toggle called Reviewed”")
	}
	return label, matched, nil
}

func requestedChoiceField(text string) (label string, options []string, matched bool, err error) {
	args, matched := fieldArguments(text, choiceFieldStart)
	if !matched {
		return "", nil, false, nil
	}
	hint := errors.New("Try “Add a choice field called Priority with Low, Medium, High”")
	parts := choiceDelimiter.Split(args, 3)
	if len(parts) != 2 || !fieldLabelPhrase.MatchString(parts[0]) || fieldClause.MatchString(args) {
		return "", nil, true, hint
	}
	return parseChoiceList(parts[0], parts[1], hint)
}
func parseChoiceList(name, list string, hint error) (string, []string, bool, error) {
	options := strings.Split(list, ",")
	if len(options) < 2 {
		return "", nil, true, hint
	}
	for i, option := range options {
		options[i] = strings.TrimSpace(option)
		if !choiceOption.MatchString(options[i]) || fieldClause.MatchString(options[i]) {
			return "", nil, true, hint
		}
	}
	return name, options, true, nil
}

var choiceEditStart = regexp.MustCompile(`(?i)^(?:please\s+)?change\s+choices\b`)
var choiceEditPhrase = regexp.MustCompile(`(?i)^(?:please +)?change +choices +for +(.+?) +to +(.+)$`)

func requestedChoiceEdit(text string) (string, []string, bool, error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	if !choiceEditStart.MatchString(text) {
		return "", nil, false, nil
	}
	hint := errors.New("Try “Change choices for Status to Queued, Active, Ready”")
	m := choiceEditPhrase.FindStringSubmatch(text)
	if m == nil || clean(text) != text || !fieldLabelPhrase.MatchString(m[1]) || fieldClause.MatchString(m[1]) || templateTo.MatchString(m[2]) {
		return "", nil, true, hint
	}
	return parseChoiceList(m[1], m[2], hint)
}
