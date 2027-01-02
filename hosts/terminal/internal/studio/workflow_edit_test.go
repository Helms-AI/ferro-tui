package studio

import "testing"

func TestWorkflowInstructionClassification(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Daily", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	for _, text := range []string{"Edit workflow Daily", "Edit workflow daily: Add a text field called Notes", "Please edit workflow Missing: Handle this privately"} {
		if !w.localDashboardRequest(text) {
			t.Errorf("workflow can escape followup guard: %s", text)
		}
	}
	for _, text := range []string{"Edit workflow engine code", "Edit workflow.yml", "Edit workflows in my application", "How do I edit workflow Daily?"} {
		if w.localDashboardRequest(text) || w.modChat(text) {
			t.Errorf("claimed unrelated request %s", text)
		}
	}
	const cmd = "Edit workflow Daily: Add a text field called Notes"
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set(cmd)
	w.busy = "other"
	if !w.modChat(cmd) || w.draft.text() != cmd || w.menu != "" || w.mods.builder.history.Revision() != 0 || !e.Current() {
		t.Fatal("busy edit should remain in Chat", w.menu, w.notice)
	}
}
