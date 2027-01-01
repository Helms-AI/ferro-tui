package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	statusReplaceForm   = regexp.MustCompile(`(?i)^(?:please\s+)?replace\s+(?:the\s+)?(?:current\s+)?status\s+pane\s+with\b`)
	statusBuildForm     = regexp.MustCompile(`(?is)^(?:please\s+)?(?:build|create|design)\s+.*?\b(?:form|workflow|mod)\b`)
	statusFormPlacement = regexp.MustCompile(`(?i)(\s+in\s+(?:the\s+)?status(?:\s+pane)?)(?:$|[\s;,:!?&|]|\.\s)`)
)

// Only explicit Status placements extend the starter grammar. Keep saved
// dashboard replacements and standalone starter requests on their own routes.
func parseStatusCreation(text string) (starter string, matched bool, err error) {
	request, matched := statusFormRequest(text)
	if !matched {
		return "", false, nil
	}
	if title, ok := starterFormRequest(request); ok {
		return title, true, nil
	}
	return "", true, errors.New("Try “Build a status report form in Status”")
}

func statusFormRequest(text string) (string, bool) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	var request string
	if prefix := statusReplaceForm.FindString(text); prefix != "" {
		if paneReplaceStart.MatchString(text) && len(prefix) < len(text) {
			return "", false
		}
		request = "Build" + text[len(prefix):]
	} else {
		start := statusBuildForm.FindString(text)
		if start == "" {
			return "", false
		}
		dest := statusFormPlacement.FindStringSubmatchIndex(text[len(start):])
		if dest == nil {
			return "", false
		}
		if len(start)+dest[3] == len(text) {
			request = text[:len(start)+dest[0]]
		}
	}
	if clean(text) != text || strings.ContainsAny(text, "\r\n") {
		return "", true
	}
	return request, true
}
