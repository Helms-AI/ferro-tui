package studio

import (
	"strings"
	"testing"
)

func TestParseWorkflowOpen(t *testing.T) {
	for text, want := range map[string]string{
		"Open workflow Release gate":              "Release gate",
		"Open my saved form Daily":                "Daily",
		"Open saved workflow release-gate":        "release-gate",
		"Please open my saved workflow QA Gate.":  "QA Gate",
		"  PLEASE OPEN saved form Daily_check.  ": "Daily_check",
		"Open my workflow Révision":               "Révision",
	} {
		if name, matched, err := parseWorkflowOpen(text); name != want || !matched || err != nil {
			t.Errorf("%q returned %q, %t, %v", text, name, matched, err)
		}
	}
	for _, text := range []string{
		"Open workflow", "Open my saved form.", "Open workflow: Private", "Open saved workflow Private; run tests",
		"Open workflow Private and publish", "Open my saved form Private then run it", "Open workflow Private\nExecute", "Open workflow ../Private",
		"Open workflow " + strings.Repeat("x", 81),
	} {
		if name, matched, err := parseWorkflowOpen(text); name != "" || !matched || err == nil || strings.Contains(err.Error(), "Private") || !strings.Contains(err.Error(), "Open workflow") {
			t.Errorf("missing local correction for %q", text)
		}
	}
	for _, text := range []string{
		"Open form Daily", "Open my form Daily", "Open workflow.yml", "Open workflow.json in the editor", "Open workflows", "How do I open workflow Daily?", "Open saved forms", "Open dashboard Release gate", "/open workflow Daily",
	} {
		if name, matched, err := parseWorkflowOpen(text); name != "" || matched || err != nil {
			t.Errorf("intercepted %q", text)
		}
	}
}
