package studio

import "testing"

func TestReviewWorkflowSelection(t *testing.T) {
	q, ok, err := parseComparisonQuestion("Please review workflow Status report with Claude Code.")
	if !ok || err != nil || q.source != "Status report" || len(q.names) != 1 || q.names[0] != "Claude Code" || q.question != "" {
		t.Error("missing named preset selector")
	}
	for _, bad := range []string{"Review workflow", "Review workflow Daily with", "Review workflow Daily with Codex: extra", "Review workflow Daily with Codex and Unknown", "Review workflow Daily\nwith Codex", "Review workflow Daily with Claude and Claude Code"} {
		if _, ok, err := parseComparisonQuestion(bad); !ok || err == nil {
			t.Errorf("did not contain %q locally", bad)
		}
	}
	for _, ordinary := range []string{"Review workflows", "Review workflowing", "Please review my workflow", "Review how the workflow runs"} {
		if _, ok, _ := parseComparisonQuestion(ordinary); ok {
			t.Errorf("intercepted %q", ordinary)
		}
	}
}
