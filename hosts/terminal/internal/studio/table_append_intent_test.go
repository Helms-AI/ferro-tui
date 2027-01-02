package studio

import (
	"strings"
	"testing"
)

func TestParseTableAppend(t *testing.T) {
	for _, tc := range []struct{ text, board, title string }{
		{"Add this table to Project board as Services", "Project board", "Services"},
		{"Add the last table to dashboard Checkout as Owners", "Checkout", "Owners"},
		{"  Please ADD this table to dashboard \"CI and QA: v1\" AS \"Services as code\". ", "CI and QA: v1", "Services as code"},
		{"Add the last table to \"Run as Admin\" as QA owners", "Run as Admin", "QA owners"},
		{"Add this table to équipe-api as Équipe QA", "équipe-api", "Équipe QA"},
	} {
		if board, title, matched, err := parseTableAppend(tc.text); !matched || err != nil || board != tc.board || title != tc.title {
			t.Errorf("%q returned %q %q %v %v", tc.text, board, title, matched, err)
		}
	}
}

func TestParseTableAppendCorrection(t *testing.T) {
	for _, text := range []string{
		"Add this table", "Add the last table to", "Add this table to dashboard as QA", "Add this table to Private", "Add this table to Private as",
		"Add this table to Private as QA as Team", "Add this table to Private as as Team", "Add this table to Private to Other as Team",
		"Add this table to \"Private\" as QA as Team", "Add this table to Private as QA then publish", "Add this table to Private as \"QA\" and send",
		"Add this table to Private as \" \"", "Add this table to Private\nrun as QA", "Add this table to\nPrivate as QA",
		"Add this table to dashboard " + strings.Repeat("x", 81) + " as QA", "Add this table to Private as " + strings.Repeat("x", 81),
	} {
		if board, title, matched, err := parseTableAppend(text); !matched || err == nil || board != "" || title != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
}

func TestParseTableAppendLeavesChatAlone(t *testing.T) {
	for _, text := range []string{
		"Add a table to Delivery", "Add this table row to Delivery", "Add this table tomorrow", "Turn this table into a searchable Mod",
		"Can you add this table to dashboard Delivery as Services?", "Ask agents: Add this table to Project board as QA",
		"Add this checklist to Project board", "Add a searchable table Services", "Search tables on Delivery", "/tables",
	} {
		if board, title, matched, err := parseTableAppend(text); matched || err != nil || board != "" || title != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
