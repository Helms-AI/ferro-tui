package studio

import "testing"

func TestIsNewExplorerReplacement(t *testing.T) {
	for _, text := range []string{
		"Replace the current project explorer with something better",
		"Replace the project explorer with a new dashboard",
		"Replace the project explorer with a new one",
		" Please replace current Project explorer with a new dashboard. ",
		"REPLACE PROJECT EXPLORER WITH SOMETHING BETTER!",
	} {
		if !isNewExplorerReplacement(text) {
			t.Errorf("missed %q", text)
		}
		if _, _, matched, err := parsePaneRequest(text); matched || err != nil {
			t.Errorf("shared route with existing dashboard picker for %q", text)
		}
	}
	for _, text := range []string{
		"Replace the current project explorer with dashboard Project explorer",
		"Replace Project explorer with dashboard Something better",
		"Replace the current project explorer with something better and save",
		"Replace the project explorer with a new one. Publish it",
		"Replace project explorer with a new dashboard for the web app",
		"Replace the project explorer with a new\ndashboard",
		"Can you replace the project explorer with something better?",
		"Replace the Tools pane with something better", "Build a project explorer",
		"Restore project explorer", "Replace the project explorer",
	} {
		if isNewExplorerReplacement(text) {
			t.Errorf("claimed %q", text)
		}
	}
}
