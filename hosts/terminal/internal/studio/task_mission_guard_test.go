package studio

import (
	"strings"
	"testing"
)

func TestTaskMissionInvalidSourceStaysLocal(t *testing.T) {
	for _, text := range []string{
		"Plan a mission from tasks on Desk",
		"Plan a mission from broken tasks on Desk",
		"Plan a mission from open tasks on Desk: " + strings.Repeat("界", inputLimit),
	} {
		q, matched, err := parseComparisonQuestion(text)
		if !matched || err == nil || q.source != "" || q.question != "" {
			t.Errorf("expected local correction for %.50s", text)
		}
	}
}
