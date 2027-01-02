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

func TestParseWorkflowHistory(t *testing.T) {
	for text, want := range map[string]string{
		"Show history for workflow Release gate":    "Release gate",
		"Show workflow history for Release gate":    "Release gate",
		"Compare versions of workflow Daily":        "Daily",
		"Show history for form Daily":               "Daily",
		"Please show form history for Équipe  QA.":  "Équipe  QA",
		"  Compare versions of FORM daily-check.  ": "daily-check",
	} {
		if name, matched, err := parseWorkflowHistory(text); !matched || name != want || err != nil {
			t.Errorf("%q returned %q, %t, %v", text, name, matched, err)
		}
		if _, matched, _ := parseDashboardHistory(text); matched {
			t.Errorf("dashboard collision for %q", text)
		}
		if _, matched, _ := parseFormRestore(text); matched {
			t.Errorf("restore collision for %q", text)
		}
	}
	for _, text := range []string{
		"Show history for workflow", "Show workflow history", "Show form history: Private", "Show history for form: Private",
		"Compare versions of workflow Private and save", "Show workflow history for Private; publish", "Show form history for Private\nrun", "Compare versions of form Private then save",
	} {
		if name, matched, err := parseWorkflowHistory(text); !matched || name != "" || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing safe correction for %q", text)
		}
	}
	for _, text := range []string{
		"Compare workflow Daily", "Preview previous workflow Daily", "Restore form Daily", "Show history for dashboard Quality", "Compare versions of dashboard Quality", "Show dashboard history for Quality",
		"Show history for workflow.yml", "Compare versions of forms", "Show my saved workflows", "Show form Mod capabilities", "How do I show workflow history for Daily?", "/history", "/mod workflows",
	} {
		if name, matched, err := parseWorkflowHistory(text); matched || name != "" || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
