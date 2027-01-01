package studio

import (
	"strings"
	"testing"
)

func TestParseDashboardHistory(t *testing.T) {
	for text, want := range map[string]string{
		"Show history for dashboard Quality":                 "Quality",
		"Show dashboard history for Quality":                 "Quality",
		"Compare versions of dashboard Quality":              "Quality",
		"  Please SHOW history for dashboard Équipe  QA.  ":  "Équipe  QA",
		"Please compare versions of dashboard quality-gate.": "quality-gate",
	} {
		if name, matched, err := parseDashboardHistory(text); !matched || err != nil || name != want {
			t.Errorf("%q got %q %t %v", text, name, matched, err)
		}
	}
	for _, text := range []string{
		"Show history for dashboard", "Show dashboard history", "Show dashboard history: Private", "Show dashboard history for.", "Compare versions of dashboard: Private",
		"Show history for dashboard Private then save", "Show dashboard history for Private and run tests",
		"Compare versions of dashboard Private; publish", "Show dashboard history for Private\nread files", "Show history for dashboard Private\u202e",
	} {
		if name, matched, err := parseDashboardHistory(text); !matched || err == nil || name != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing local correction for %q", text)
		}
	}
	for _, text := range []string{
		"Show history for dashboard.json", "Compare versions of dashboards", "Show dashboard templates", "Show dashboard Mod capabilities",
		"How do I show history for dashboard Quality?", "Compare workflow Daily", "Preview previous dashboard Quality", "Show my dashboards",
		"Show history for this repo", "Compare versions of the compiler", "/history", "/mod dashboards",
	} {
		if name, matched, err := parseDashboardHistory(text); matched || err != nil || name != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
