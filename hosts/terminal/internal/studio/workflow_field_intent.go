package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	workflowFieldStart = regexp.MustCompile(`(?is)^(?:please\s+)?(?:replace|turn)\s+.*\b(?:with|into)\s+(?:a\s+)?(?:text\s+)?field\b`)
	workflowFieldEdit  = regexp.MustCompile(`(?i)^(?:please +)?(replace|turn) +(?:"([^"]+)"|“([^“”]+)”) +(with|into) +a +(?:text +)?field +(?:called|named) +(.+?)\.?$`)
)

// Only the quoted source is literal. Preserve its case, whitespace and
// punctuation, including conjunctions that indicate extra edits in the label.
func requestedWorkflowField(text string) (literal, label string, matched bool, err error) {
	text = strings.TrimSpace(text)
	if !workflowFieldStart.MatchString(text) {
		return "", "", false, nil
	}
	m := workflowFieldEdit.FindStringSubmatch(text)
	if m != nil && clean(text) == text {
		literal, label = m[2]+m[3], m[5]
		paired := strings.EqualFold(m[1], "replace") == strings.EqualFold(m[4], "with")
		if paired && strings.TrimSpace(literal) != "" && fieldLabelPhrase.MatchString(label) && !fieldClause.MatchString(label) {
			return literal, label, true, nil
		}
	}
	return "", "", true, errors.New(`Try ‘Replace "main" with a field called Branch’`)
}
