package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestParseTaskView(t *testing.T) {
	for _, tc := range []struct {
		text, board string
		scope       mod.TaskScope
	}{
		{"Show tasks on Desk", "Desk", ""},
		{"Show active tasks on dashboard Desk", "Desk", mod.TasksActive},
		{"List pending tasks on team_board", "team_board", mod.TasksPending},
		{` Please LIST completed tasks on dashboard "CI and QA: v1". `, "CI and QA: v1", mod.TasksCompleted},
		{"show OPEN tasks on Équipe-API", "Équipe-API", mod.TasksOpen},
	} {
		board, scope, matched, err := parseTaskView(tc.text)
		if !matched || err != nil || board != tc.board || scope != tc.scope {
			t.Errorf("%q got %q %q %v %v", tc.text, board, scope, matched, err)
		}
	}
}
func TestParseTaskViewGuards(t *testing.T) {
	for _, text := range []string{"Show active tasks on", "List completed tasks on dashboard", "Show open tasks on Private and run tests", "Show pending tasks on Private on Other", "List active tasks on Private\nmore", "Show open tasks on ../Private", "List completed tasks on " + strings.Repeat("x", 81)} {
		if board, scope, matched, err := parseTaskView(text); !matched || err == nil || board != "" || scope != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe correction %q", text)
		}
	}
	for _, text := range []string{"Show active tasks", "List open tasks on-call", "List completed tasks online", "How can I show open tasks on Desk?", "Ask agents about active tasks on Desk: Why?", "Show overdue tasks on Desk"} {
		if board, scope, matched, err := parseTaskView(text); matched || err != nil || board != "" || scope != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
