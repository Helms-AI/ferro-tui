package studio

import "testing"

func TestLocalDashboardRequestClassification(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.draft.set("unsent note")
	w.notice = "untouched"
	for _, text := range []string{"Explain dashboard Pulse", " Please inspect dashboard Missing ", "Duplicate dashboard Quality as Release", "Copy dashboard: Missing", "Restore dashboard Pulse", "Preview previous dashboard Pulse", "What can dashboard Mods do?", "Show me dashboard templates", "Build me a dashboard beside Chat", "Design a Mod", "Create a Mod", "Edit my saved dashboard Quality", "Revise my saved dashboard Missing"} {
		if !w.localDashboardRequest(text) {
			t.Errorf("route missed %q", text)
		}
	}
	for _, text := range []string{"Please explain the git status", "Build the project", "Inspect the dashboard implementation", "Change my saved panel colors in the app source"} {
		if w.localDashboardRequest(text) {
			t.Errorf("ordinary message blocked %q", text)
		}
	}
	if w.menu != "" || w.notice != "untouched" || w.draft.text() != "unsent note" || !e.Current() {
		t.Fatal("classification mutated state")
	}
}
