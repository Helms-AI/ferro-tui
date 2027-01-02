package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSetDashboardOpenKeyFromChat(t *testing.T) {
	w, original := offlineRevisionFixture(t, "chat")
	const request = "Set shortcut Alt+3 for dashboard Quality"
	w.draft.set(request)
	w.attachment = "private notes"
	w.history = []turn{{who: "You", body: "private history"}}
	checkLocal := func() {
		t.Helper()
		if w.attachment != "private notes" || len(w.history) != 1 || w.history[0].body != "private history" || w.busy != "" || w.parallel.busy() || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || w.mods.builder.replies != nil {
			t.Fatal("shortcut request changed Chat context or dispatched work", w.notice)
		}
	}
	review := func() {
		t.Helper()
		keyboard(w, tcell.KeyEnter)
		if !w.localDashboardRequest(request) || w.confirm == nil || !strings.Contains(w.question, "Quality") || !strings.Contains(w.question, "Alt+3") || strings.Contains(w.question, w.attachment) || strings.Contains(w.question, "private history") {
			t.Fatal("expected local shortcut review", w.menu, w.notice)
		}
		if !original.Current() || w.active().Pane != "chat" || len(w.layout.leaves()) != 1 {
			t.Fatal("review changed the dashboard or opened a pane")
		}
		checkLocal()
	}
	review()
	keyboard(w, tcell.KeyEscape)
	if w.confirm != nil || !original.Current() || w.draft.text() != request || w.menu != "" || w.active().Pane != "chat" {
		t.Fatal("cancel lost the draft or changed the dashboard", w.notice)
	}
	checkLocal()
	review()
	typeText(w, "y")
	finishRevisionScan(t, w)
	current := w.modNamed(original.ID)
	if current == nil || current.Path != original.Path || !current.Current() || current.OpenKey != "3" || strings.Contains(current.Source, "private notes") || strings.Contains(current.Source, "private history") {
		t.Fatal("expected the registered dashboard to reload with its shortcut", w.notice)
	}
	if w.menu != "" || w.confirm != nil || w.active().Pane != "chat" || len(w.layout.leaves()) != 1 {
		t.Fatal("saving shortcut unexpectedly opened a pane", w.menu, w.notice)
	}
	checkLocal()
	w.draft.set("private draft")
	keyboard(w, tcell.KeyF9)
	s := composerScreen(t, 120, 40)
	w.paint(s)
	if w.menu != "Mods" || !strings.Contains(screenText(s), "Alt+3") {
		t.Fatal("missing shortcut after rescan", w.menu, w.notice)
	}
	w.key(tcell.NewEventKey(tcell.KeyRune, '3', tcell.ModAlt))
	if w.menu != "" || w.active().Pane != "mod" || w.active().Mod != original.ID || w.confirm != nil || w.draft.text() != "private draft" {
		t.Fatal("expected Alt+3 to open only Quality", w.menu, w.notice)
	}
	checkLocal()
}
