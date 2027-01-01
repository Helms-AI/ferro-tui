package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	statusPickerStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:show\s+status\s+pane\s+choices|restore\s+built-in\s+status)\b`)
	statusFormStart   = regexp.MustCompile(`(?i)^(?:please\s+)?use\s+form(?:\s+|:)`)
	statusDestination = regexp.MustCompile(`(?i)(?:^|\s)in\s+status\b`)
)

// Keep the picker and form lookup local. Requiring the Status destination
// leaves requests about implementing forms in application code alone.
func parseStatusRequest(text string) (name string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	if prefix := statusPickerStart.FindString(text); prefix != "" {
		if prefix != text || clean(text) != text {
			return "", true, errors.New("Try “Show Status pane choices”")
		}
		return "", true, nil
	}
	prefix := statusFormStart.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	args := text[len(prefix):]
	dest := statusDestination.FindStringIndex(args)
	if dest == nil {
		return "", false, nil
	}
	name = strings.TrimSpace(args[:dest[0]])
	if name == "" || len(name) > 80 || dest[1] != len(args) || strings.HasSuffix(prefix, ":") || strings.HasPrefix(name, ":") || clean(text) != text {
		return "", true, errors.New("Try “Use form Team greeting in Status”")
	}
	return name, true, nil
}
