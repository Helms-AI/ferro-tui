package studio

import (
	"strings"
	"testing"
)

func TestPaneReplacementAliases(t *testing.T) {
	for _, target := range builtins {
		for _, prefix := range []string{"Replace ", "Please replace the current "} {
			input := prefix + target.Label + " pane with dashboard Pulse."
			pane, name, matched, err := parsePaneRequest(input)
			if !matched || err != nil || pane.ID != target.ID || name != "Pulse" {
				t.Errorf("%q got %s %q %t %v", input, pane.ID, name, matched, err)
			}
		}
	}
	for input, want := range map[string]string{
		"Replace Project explorer with dashboard Project explorer":           "Project explorer",
		"Please replace the current project explorer with dashboard team-2.": "team-2",
		"Replace current Project explorer with dashboard Release QA":         "Release QA",
		"Restore project explorer":                                           "", "Restore the built-in Project explorer.": "", "Please restore the project explorer": "", "Restore built-in project explorer": "",
	} {
		pane, name, matched, err := parsePaneRequest(input)
		if !matched || err != nil || pane.Label != "Project" || name != want {
			t.Errorf("%q got %s %q %t %v", input, pane.ID, name, matched, err)
		}
	}
}

func TestPaneReplacementCorrection(t *testing.T) {
	for _, input := range []string{
		"Replace project explorer with dashboard", "Replace the Tools pane with dashboard: Private",
		"Replace Tools pane with dashboard Private then publish", "Replace project explorer with dashboard Private and send",
		"Replace Tools pane with dashboard Private. Publish", "Replace Tools pane with dashboard Private && send",
		"Replace the Tools pane with dashboard Private with dashboard Other",
		"Replace Tools pane with dashboard Private\nMore", "Replace Review pane with dashboard " + strings.Repeat("x", 81),
		"Restore the built-in project explorer then publish", "Replace Tools pane with",
	} {
		if _, name, matched, err := parsePaneRequest(input); !matched || name != "" || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe correction for %q", input)
		}
	}
}

func TestPaneReplacementLeavesChatAlone(t *testing.T) {
	for _, input := range []string{
		"How do I replace the Tools pane with dashboard Pulse?", "Replace tools.go with dashboard code",
		"Replace the project explorer icon in the app", "Replace the Tools pane with a searchable list",
		"Replace project explorer with a React component", "Replace dashboard title with dashboard name",
		"Restore project explorer styles in the app", "Replace tab Tools with dashboard Pulse", "Restore built-in Status",
	} {
		if _, name, matched, err := parsePaneRequest(input); matched || name != "" || err != nil {
			t.Errorf("claimed %q", input)
		}
	}
}
