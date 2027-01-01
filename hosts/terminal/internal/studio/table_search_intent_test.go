package studio

import (
	"strings"
	"testing"
)

func TestParseTableSearch(t *testing.T) {
	for text, want := range map[string]string{
		"Search tables on Delivery":                               "Delivery",
		"Browse tables on dashboard Delivery":                     "Delivery",
		"  Please SEARCH tables on dashboard \"CI and QA: v1\". ": "CI and QA: v1",
		"Browse tables on \"Dashboard on call\"":                  "Dashboard on call",
		"Search tables on Équipe-API":                             "Équipe-API",
		"Browse tables on team_board":                             "team_board",
	} {
		if board, matched, err := parseTableSearch(text); !matched || err != nil || board != want {
			t.Errorf("%q returned %q %v %v", text, board, matched, err)
		}
	}
}

func TestParseTableSearchCorrection(t *testing.T) {
	for _, text := range []string{
		"Search tables on", "Browse tables on dashboard", "Search tables on \" \"", "Browse tables on dashboard \"Private",
		"Search tables on Private and run tests", "Browse tables on Private then publish", "Search tables on Private on Other",
		"Search tables on \"Private\" and send", "Browse tables on Private\nrun", "Search tables on\nPrivate", "Search tables on dashboard " + strings.Repeat("x", 81),
	} {
		if board, matched, err := parseTableSearch(text); !matched || err == nil || board != "" || strings.Contains(err.Error(), "Private") || !strings.Contains(err.Error(), "Search tables on") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
}

func TestParseTableSearchLeavesChatAlone(t *testing.T) {
	for _, text := range []string{
		"Search tables", "Browse tables", "Search tables online", "Search tables on-call", "Search table on Delivery", "Browse dashboard Delivery",
		"How can I search tables on Delivery?", "Can you browse tables on dashboard Delivery?", "Ask agents: Search tables on Delivery",
		"Search tables in my repo", "Show tasks on Project board", "Show tables on Delivery", "/tables",
	} {
		if board, matched, err := parseTableSearch(text); matched || err != nil || board != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
