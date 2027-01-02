package studio

import "testing"

func TestWorkflowLibraryRequest(t *testing.T) {
	w := fixture(t)
	w.draft.set("private draft")
	w.attachment = "private file"
	for _, text := range []string{"Show my saved workflows", "List saved workflows", "Browse workflows", "/mod workflows", "  Please SHOW MY SAVED WORKFLOWS.  "} {
		if !w.workflowLibraryRequest(text) {
			t.Errorf("missed %q", text)
		}
	}
	for _, text := range []string{"Open workflow Daily", "Show my saved workflows in a table", "List saved workflows and run tests", "Browse workflows\nOpen Daily", "Browse workflows for this repo", "How do I browse workflows?", "/mod workflows Daily", "/workflows", "Create a workflow from this chat"} {
		if w.workflowLibraryRequest(text) {
			t.Errorf("claimed %q", text)
		}
	}
	if w.menu != "" || w.draft.text() != "private draft" || w.attachment != "private file" {
		t.Fatal("classification changed workspace")
	}
}

func TestWorkflowLibraryRequestRegisteredMod(t *testing.T) {
	for _, field := range []string{"id", "name"} {
		m := previewExample()
		if field == "id" {
			m.ID = "workflows"
		} else {
			m.Name = "Workflows"
		}
		w, _ := withMod(t, m, nil)
		t.Cleanup(w.mods.stop)
		if w.workflowLibraryRequest("/mod workflows") {
			t.Errorf("claimed registered %s", field)
		}
		if !w.workflowLibraryRequest("Browse workflows") {
			t.Errorf("registered %s blocked plain request", field)
		}
	}
}
