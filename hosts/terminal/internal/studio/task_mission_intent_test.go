package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTaskMissionIntent(t *testing.T) {
	for _, tc := range []struct {
		text        string
		scope       mod.TaskScope
		board, goal string
		names       []string
	}{
		{"Plan a mission from open tasks on Desk", mod.TasksOpen, "Desk", "", nil},
		{"Please plan a mission from active tasks on Team board: Review risk", mod.TasksActive, "Team board", "Review risk", nil},
		{"Plan a mission with Codex from pending tasks on Desk: Check rollout", mod.TasksPending, "Desk", "Check rollout", []string{"Codex"}},
		{`Plan a mission with Codex and Claude Code from completed tasks on "Notes: release": Audit: check rollback`, mod.TasksCompleted, "Notes: release", "Audit: check rollback", []string{"Codex", "Claude Code"}},
		{"Plan a mission: Derive a checklist from open tasks on Desk: include tests", "", "", "Derive a checklist from open tasks on Desk: include tests", nil},
	} {
		t.Run(tc.text, func(t *testing.T) {
			q, matched, err := parseComparisonQuestion(tc.text)
			if !matched || err != nil || q.scope != tc.scope || q.source != tc.board || q.title != "" || !slices.Equal(q.names, tc.names) || !strings.HasPrefix(q.question, missionBrief) {
				t.Fatalf("unexpected task mission %+v, matched=%t, err=%v", q, matched, err)
			}
			goal := strings.TrimPrefix(q.question, missionBrief)
			if tc.goal == "" {
				if !strings.Contains(strings.ToLower(goal), "task") {
					t.Errorf("missing default task objective: %q", goal)
				}
			} else if goal != tc.goal {
				t.Errorf("expected literal objective %q, got %q", tc.goal, goal)
			}
		})
	}
}

func TestTaskMissionCorrections(t *testing.T) {
	for _, text := range []string{
		"Plan a mission from open tasks on Private:   ",
		"Plan a mission from pending tasks on Private then publish",
		"Plan a mission from active tasks on Private and run tests",
		"Plan a mission from completed tasks on Private\nRun tests",
	} {
		q, matched, err := parseComparisonQuestion(text)
		if !matched || err == nil || strings.Contains(err.Error(), "Private") || q.source != "" || q.question != "" {
			t.Errorf("expected a local correction for %q, got %+v, matched=%t, err=%v", text, q, matched, err)
		}
	}
}
