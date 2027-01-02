package studio

import (
	"errors"
	"regexp"
	"strings"
)

var workflowImportStart = regexp.MustCompile(`(?i)^(?:please\s+)?import\s+workflow\s+template(?:\s+|[:;,!?]|$)`)

// Keep the original path for the editable field. Expansion and file access
// happen only after the user confirms it.
func parseWorkflowImport(text string) (path string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := workflowImportStart.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	hint := errors.New("Try “Import workflow template from team.json”")
	if clean(text) != text || strings.ContainsAny(prefix, ":;,!?") {
		return "", true, hint
	}
	args := strings.TrimSpace(text[len(prefix):])
	if args == "" {
		return "", true, nil
	}
	from, path, _ := strings.Cut(args, " ")
	path = strings.TrimSpace(path)
	if !strings.EqualFold(from, "from") || path == "" || len(path) > 4096 || strings.HasSuffix(path, "/") ||
		templateFrom.MatchString(path) || dashboardCopyContinuation.MatchString(path) || strings.ContainsAny(path, "&|") {
		return "", true, hint
	}
	return path, true, nil
}
