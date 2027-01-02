package studio

import (
	"errors"
	"regexp"
	"strings"
)

var formRestoreStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:restore|preview\s+previous)\s+form(?:\s+|:|$)`)

var workflowCompareStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:compare|preview\s+previous)\s+workflow(?:\s+|[:;,!?]|$)`)

// Preserve the exact name for local lookup. A malformed restore request
// still belongs in Chat for correction, including in the follow-up editor.
func parseFormRestore(text string) (name string, matched bool, err error) {
	if name, matched, err := namedModRequest(text, workflowCompareStart, "Compare workflow Weekly Review"); matched {
		return name, true, err
	}
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := formRestoreStart.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	name = strings.TrimSpace(text[len(prefix):])
	if name == "" || strings.HasSuffix(prefix, ":") || strings.HasPrefix(name, ":") ||
		clean(text) != text || strings.ContainsAny(name, ";|") || strings.Contains(name, "&&") {
		return "", true, errors.New("Try “Restore form Team greeting”")
	}
	return name, true, nil
}
