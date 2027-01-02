package studio

import (
	"strings"
	"testing"
)

func TestParseStatusCreation(t *testing.T) {
	for text, want := range map[string]string{
		"Replace the Status pane with a status report form":                   "Status report",
		"Build a status report form in Status":                                "Status report",
		"  Please replace the current STATUS pane with a new greeting form. ": "Greeting",
		"Create me a greeting form in the Status pane":                        "Greeting",
		"Design a pull request review workflow in Status.":                    "Pull request review",
		"Replace Status pane with a PR review form":                           "Pull request review",
		"Build a Mod that helps me review pull requests in Status":            "Pull request review",
	} {
		if got, matched, err := parseStatusCreation(text); got != want || !matched || err != nil {
			t.Errorf("%q got %q, %t, %v", text, got, matched, err)
		}
	}
}

func TestStatusCreationCorrections(t *testing.T) {
	for _, text := range []string{
		"Replace the Status pane with", "Replace Status pane with a private form", "Replace Status pane with a greeting form and run tests",
		"Build a private workflow in Status", "Create a greeting form in Status then publish private",
		"Build a status report form in Status in Status", "Create a greeting form in Status; private",
		"Build a greeting form\nin Status", "Replace Status pane with a greeting form\nprivate",
		"Build a greeting form called Private in Status", "Create a pull request review workflow in Status?",
	} {
		if got, matched, err := parseStatusCreation(text); got != "" || !matched || err == nil || !strings.Contains(err.Error(), "Status") || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("missing safe local correction for %q", text)
		}
	}
}

func TestStatusCreationOtherRoutes(t *testing.T) {
	for _, text := range []string{
		"How can I build a greeting form in Status?", "Build a greeting form", "Build a status report form called Daily",
		"Use form Greeting in Status", "Replace the Status pane with dashboard Pulse", "Replace the Tools pane with a greeting form",
		"Build a greeting form in statusbar", "Build a greeting form in status.go", "Build a greeting form for the website",
		"Create a test in status.go", "Create a dashboard in Status", "Restore built-in Status", "Show Status pane choices",
	} {
		if got, matched, err := parseStatusCreation(text); got != "" || matched || err != nil {
			t.Errorf("intercepted %q", text)
		}
	}
}
