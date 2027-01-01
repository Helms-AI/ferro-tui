package studio

import (
	"errors"
	"regexp"
	"strings"
)

var workflowExportStart = regexp.MustCompile(`(?i)^(?:please\s+)?export\s+workflow(?:\s+|[:;,!?]|$)`)

func parseWorkflowExport(text string) (name, path string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := workflowExportStart.FindString(text)
	if prefix == "" {
		return "", "", false, nil
	}
	hint := errors.New("Try “Export workflow Release gate to team.json”")
	args := strings.TrimSpace(text[len(prefix):])
	if clean(text) != text || !strings.HasSuffix(prefix, " ") || dashboardCopyContinuation.MatchString(args) || repairModContinuation.MatchString(args) || strings.ContainsAny(args, "&|") {
		return "", "", true, hint
	}
	name = args
	// Never guess where the workflow name ends if there are multiple “to” words.
	if split := templateTo.FindStringIndex(args); split != nil {
		name = strings.TrimSpace(args[:split[0]])
		path = strings.TrimSpace(args[split[1]:])
		if path == "" || len(path) > 4096 || strings.HasSuffix(path, "/") || templateTo.MatchString(path) {
			return "", "", true, hint
		}
	}
	if len(name) > 80 || !repairModName.MatchString(name) {
		return "", "", true, hint
	}
	return name, path, true, nil
}
