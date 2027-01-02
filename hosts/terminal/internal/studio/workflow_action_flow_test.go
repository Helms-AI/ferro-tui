package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestWorkflowActionFlow(t *testing.T) {
	w, saved, brief, calls := renderedMission(t)
	const request = "private unsent Chat draft"
	origin := w.active()
	if origin.Pane != "mod" || origin.Mod != saved.ID {
		t.Fatal("expected focused workflow")
	}
	w.draft.set(request)
	w.attachment = "private notes"
	w.history = []turn{{who: "You", body: "private history"}}
	screen := composerScreen(t, 120, 36)
	w.paint(screen)
	keyboard(w, tcell.KeyCtrlP)
	const action = "Plan a mission from workflow"
	typeText(w, action)
	if rows := w.options(); w.menu != "Commands" || len(rows) != 1 || rows[0].label != action {
		t.Fatal("missing mission action for rendered workflow", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	checkMissionReview(t, w, brief, calls)
	if w.active() != origin || w.mods.forms[saved.ID].result != brief || w.menu != "" || w.draft.text() != request || w.attachment != "private notes" || len(w.history) != 1 || calls.Load() != 0 || w.parallel.busy() || w.busy != "" || !saved.Current() {
		t.Fatal("cancel dispatched work or changed the original Chat or workflow", w.notice)
	}
}
