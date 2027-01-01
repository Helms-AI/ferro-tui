package studio

import (
	"strings"
	"testing"
)

func TestWorkflowMissionSyntax(t *testing.T) {
	q, ok, err := parseComparisonQuestion("Please plan a mission using workflow Release plan: Cover rollback: no network")
	if !ok || err != nil || q.source != "Release plan" || !strings.HasSuffix(q.question, "Cover rollback: no network") {
		t.Fatal(q, ok, err)
	}
	for _, bad := range []string{"Plan a mission using workflow", "Plan a mission\tusing workflow Daily", "Plan a mission using workflow A using workflow B", "Plan a mission using workflow Daily:", "Plan a mission using workflow Daily: " + strings.Repeat("a", inputLimit)} {
		if _, ok, err := parseComparisonQuestion(bad); !ok || err == nil {
			t.Error("malformed selector must stay local")
		}
	}
	q, ok, err = parseComparisonQuestion("Plan a mission: test using workflow Daily")
	if !ok || err != nil || q.source != "" {
		t.Fatal("objective reinterpreted")
	}
}
