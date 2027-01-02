package studio

import (
	"strings"
	"testing"
)

func TestParseTaskBrowser(t *testing.T) {
	for text, want := range map[string]string{
		"Show tasks on Project board":                          "Project board",
		"List tasks on dashboard Git":                          "Git",
		"  Please LIST tasks on dashboard \"CI and QA: v1\". ": "CI and QA: v1",
		"Show tasks on \"Dashboard on call\"":                  "Dashboard on call",
		"Show tasks on Équipe-API":                             "Équipe-API",
		"List tasks on team_board":                             "team_board",
	} {
		if board, matched, err := parseTaskBrowser(text); !matched || err != nil || board != want {
			t.Errorf("%q returned %q %v %v", text, board, matched, err)
		}
	}
}

func TestParseTaskBrowserCorrection(t *testing.T) {
	for _, text := range []string{
		"Show tasks on", "Show tasks on\nPrivate", "List tasks on dashboard", "Show tasks on \" \"", "List tasks on dashboard \"Private",
		"Show tasks on Private and run tests", "List tasks on Private then publish", "Show tasks on Private on Other",
		"Show tasks on \"Private\" and send", "List tasks on Private\nrun", "Show tasks on dashboard " + strings.Repeat("x", 81),
	} {
		if board, matched, err := parseTaskBrowser(text); !matched || err == nil || board != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
}

func TestParseTaskBrowserLeavesChatAlone(t *testing.T) {
	for _, text := range []string{
		"Show tasks", "List tasks", "Show tasks online", "Show tasks on-call", "Show task on Project board", "Show dashboard Git",
		"How can I show tasks on Project board?", "Can you list tasks on dashboard Git?", "Ask agents: Show tasks on Project board",
		"List tasks in my repo", "Show tasks for project Git", "/tasks",
	} {
		if board, matched, err := parseTaskBrowser(text); matched || err != nil || board != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
