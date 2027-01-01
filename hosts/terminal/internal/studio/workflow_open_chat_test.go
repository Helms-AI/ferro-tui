package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestOpenWorkflowFromChat(t *testing.T) {
	m := modWizard{name: "Release gate", menu: "Team", kind: 2}.manifest()
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private attachment"
	for i, request := range []string{"Open workflow Release gate", "Open my saved form release-gate"} {
		if !w.localDashboardRequest(request) {
			t.Fatal("follow-up would be sent to provider")
		}
		w.draft.set(request)
		keyboard(w, tcell.KeyEnter)
		if w.active().Mod != e.ID || w.draft.text() != "" || w.attachment != "private attachment" || w.confirm != nil || w.busy != "" || len(w.history) > 0 || w.mods.forms[e.ID].result != "" || len(w.layout.leaves()) != 2 {
			t.Fatal("did not focus the pane locally", w.notice)
		}
		if i == 0 {
			typeText(w, "private form input")
			w.focus = 0
		}
	}
	if w.mods.forms[e.ID].fields["subject"].text() != "private form input" {
		t.Fatal("lost local values")
	}
}

func TestFailedWorkflowOpenPreservesDraft(t *testing.T) {
	for _, request := range []string{"Open workflow Missing", "Open workflow Daily", "Open workflow Daily and run tests", "/mod Daily"} {
		w, _ := withMod(t, modWizard{name: "Daily", menu: "Team"}.manifest(), nil)
		t.Cleanup(w.mods.stop)
		w.layout, w.focus = node{Pane: "chat"}, 0
		for range 6 {
			old := w.layout
			w.layout = node{Split: "row", Ratio: 50, A: &old, B: &node{Pane: "chat"}}
		}
		if w.layout.validate(0) != nil {
			t.Fatal("invalid setup")
		}
		w.draft.set(request)
		keyboard(w, tcell.KeyEnter)
		if w.draft.text() != request || w.notice == "" || w.active().Pane != "chat" || len(w.layout.leaves()) != 7 || len(w.history) > 0 || w.busy != "" {
			t.Errorf("lost draft %q %q", request, w.notice)
		}
	}
}
