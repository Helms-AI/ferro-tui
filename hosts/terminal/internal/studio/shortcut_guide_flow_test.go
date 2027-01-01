package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestShortcutGuideStagesDashboardKey(t *testing.T) {
	w, saved := offlineRevisionFixture(t, "chat")
	const request = "Show Mod shortcuts"
	const staged = "Set shortcut Alt+1 for dashboard quality"
	w.draft.set(request)
	w.attachment = "private notes"
	checkLocal := func() {
		t.Helper()
		if !saved.Current() || w.active().Pane != "chat" || w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" || w.parallel.busy() || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || w.mods.builder.replies != nil {
			t.Fatal("shortcut guide changed the dashboard, dispatched work or lost Chat context", w.notice)
		}
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Mod shortcuts" || !w.localDashboardRequest(request) || w.confirm != nil {
		t.Fatal("expected local shortcut guide", w.menu, w.notice)
	}
	typeText(w, "missing")
	if len(w.options()) != 0 {
		t.Fatal("search retained an unrelated Mod")
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Quality")
	if rows := w.options(); len(rows) != 1 || !strings.Contains(rows[0].label, "Quality") {
		t.Fatal("expected only the Quality dashboard")
	}
	keyboard(w, tcell.KeyEnter)
	if rows := w.options(); w.menu == "" || w.confirm != nil || len(rows) == 0 || w.choice != 0 || !strings.Contains(rows[0].label, "Alt+1") {
		t.Fatal("expected first available key Alt+1", w.menu, w.notice)
	}
	checkLocal()
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || w.confirm != nil || w.draft.text() != staged {
		t.Fatal("expected only a staged shortcut request by ID", w.menu, w.draft.text())
	}
	checkLocal()
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "Quality") || !strings.Contains(w.question, "Alt+1") || strings.Contains(w.question, w.attachment) {
		t.Fatal("expected a separate shortcut review", w.menu, w.notice)
	}
	checkLocal()
	keyboard(w, tcell.KeyEscape)
	if w.confirm != nil || w.draft.text() != staged {
		t.Fatal("cancel lost the staged request")
	}
	checkLocal()
}
