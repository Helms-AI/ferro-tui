package studio

import (
	"strings"
	"testing"
)

func TestParseChecklistAppend(t *testing.T) {
	for text, want := range map[string]string{
		"Add this checklist to Project board":                          "Project board",
		"Add the last checklist to dashboard Checkout":                 "Checkout",
		"  Please ADD this checklist to dashboard \"CI and QA: v1\". ": "CI and QA: v1",
		"Add the last checklist to \"Road to release\"":                "Road to release",
		"Add this checklist to Équipe-API":                             "Équipe-API",
		"Add this checklist to team_board":                             "team_board",
	} {
		if board, matched, err := parseChecklistAppend(text); !matched || err != nil || board != want {
			t.Errorf("%q returned %q %v %v", text, board, matched, err)
		}
	}
}

func TestParseChecklistAppendCorrection(t *testing.T) {
	for _, text := range []string{
		"Add this checklist", "Add the last checklist to", "Add this checklist to dashboard", "Add this checklist to \" \"", "Add this checklist to dashboard \"Private",
		"Add this checklist to Private and run tests", "Add the last checklist to Private then publish", "Add this checklist to Private to Other",
		"Add this checklist to \"Private\" and send", "Add this checklist to Private\nrun", "Add this checklist to\nPrivate", "Add this checklist to dashboard " + strings.Repeat("x", 81),
	} {
		if board, matched, err := parseChecklistAppend(text); !matched || err == nil || board != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
}

func TestParseChecklistAppendLeavesChatAlone(t *testing.T) {
	for _, text := range []string{
		"Add a checklist to Delivery", "Add this checklist item to Delivery", "Add this checklist tomorrow", "Turn this checklist into a project board",
		"Can you add this checklist to dashboard Delivery?", "Ask agents: Add this checklist to Project board",
		"Add task Review API", "Add a link to Project tasks", "Show tasks on Project board", "/tasks",
	} {
		if board, matched, err := parseChecklistAppend(text); matched || err != nil || board != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
