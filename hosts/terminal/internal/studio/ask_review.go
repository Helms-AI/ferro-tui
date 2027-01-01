package studio

import (
	"errors"
	"regexp"
	"strings"
)

var workflowReviewStart = regexp.MustCompile(`(?i)^(?:please,?\s+)?review\s+workflow\b`)
var workflowReviewWith = regexp.MustCompile(`(?i) +with\b`)

// A saved question is only resolved after verifying the rendered form.
// Do not interpret extra text as an override or silently drop recipients.
func parseWorkflowReview(text string) (comparisonQuestion, bool, error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	start := workflowReviewStart.FindString(text)
	if start == "" {
		return comparisonQuestion{}, false, nil
	}
	hint := errors.New("Try “Review workflow Daily with Codex and Claude Code”")
	if clean(text) != text || strings.Contains(text, ":") {
		return comparisonQuestion{}, true, hint
	}
	var names []string
	if marker := workflowReviewWith.FindStringIndex(text); marker != nil {
		selector := text[marker[1]:]
		if !strings.HasPrefix(selector, " ") {
			return comparisonQuestion{}, true, hint
		}
		recipients, _, ok, err := parseAgentQuestion("Ask" + selector + ": review")
		if !ok || err != nil {
			return comparisonQuestion{}, true, hint
		}
		names = recipients
		text = text[:marker[0]]
	}
	source, valid := workflowSelector(text, len(start))
	if !valid {
		return comparisonQuestion{}, true, hint
	}
	return comparisonQuestion{names: names, source: source, workflowReview: true}, true, nil
}
