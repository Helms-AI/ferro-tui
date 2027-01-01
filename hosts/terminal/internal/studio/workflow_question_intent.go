package studio

import (
	"errors"
	"regexp"
	"strings"
)

var workflowQuestionMarker = regexp.MustCompile(`(?i)\s+using\s+workflow\b`)

// Inspect only the selector before the first colon. The question itself can
// contain examples of this command, including their own workflow names.
func parseWorkflowQuestion(text string) (names []string, workflow, question string, matched bool, err error) {
	header, body, hasColon := strings.Cut(strings.TrimSpace(text), ":")
	if !sourceQuestionStart.MatchString(header) {
		return nil, "", "", false, nil
	}
	marker := workflowQuestionMarker.FindStringIndex(header)
	if marker == nil {
		return nil, "", "", false, nil
	}
	hint := errors.New("Try “Ask agents using workflow Release gate: What is missing?”")
	workflow, valid := workflowSelector(header, marker[1])
	if !hasColon || !valid {
		return nil, "", "", true, hint
	}
	names, question, matched, err = parseAgentQuestion(header[:marker[0]] + ":" + body)
	if !matched || err != nil {
		return nil, "", "", true, hint
	}
	return names, workflow, question, true, nil
}

func workflowSelector(header string, end int) (string, bool) {
	raw := header[end:]
	workflow := strings.TrimSpace(raw)
	if clean(header) != header || !strings.HasPrefix(raw, " ") || len(workflow) > 80 || !repairModName.MatchString(workflow) || repairModContinuation.MatchString(workflow) || workflowQuestionMarker.MatchString(raw) {
		return "", false
	}
	return workflow, true
}
