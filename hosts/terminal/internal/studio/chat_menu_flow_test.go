package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMoveDashboardMenuFromChat(t *testing.T) {
	w, original := offlineRevisionFixture(t, "chat")
	const request = "Move dashboard Quality to the Tools menu"
	w.draft.set(request)
	w.attachment = "private notes"
	w.history = []turn{{who: "You", body: "private history"}}
	checkLocal := func() {
		t.Helper()
		if w.attachment != "private notes" || len(w.history) != 1 || w.history[0].body != "private history" || w.busy != "" || w.parallel.busy() || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || w.mods.builder.replies != nil {
			t.Fatal("menu change request changed Chat context or dispatched work", w.notice)
		}
	}
	review := func() {
		t.Helper()
		keyboard(w, tcell.KeyEnter)
		if !w.localDashboardRequest(request) || w.confirm == nil || !strings.Contains(w.question, "Quality") || !strings.Contains(w.question, "Team") || !strings.Contains(w.question, "Tools") || strings.Contains(w.question, w.attachment) || strings.Contains(w.question, "private history") {
			t.Fatal("expected local menu change review", w.menu, w.notice)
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
	if current == nil || current.Path != original.Path || !current.Current() || current.Menu != "Tools" || strings.Contains(current.Source, "private notes") || strings.Contains(current.Source, "private history") {
		t.Fatal("expected the registered dashboard to reload with its menu change", w.notice)
	}
	if w.menu != "" || w.confirm != nil || w.active().Pane != "chat" || len(w.layout.leaves()) != 1 {
		t.Fatal("saving menu change unexpectedly opened a pane", w.menu, w.notice)
	}
	checkLocal()

	count := 0
	for _, cmd := range w.commands {
		if cmd.ID == "mod."+original.ID {
			count++
			if cmd.Label != original.Name || cmd.Risk != "mod" || !w.ready[cmd.ID] {
				t.Fatal("wrong Tools contribution", cmd)
			}
		}
	}
	if count != 1 {
		t.Fatal("expected exactly one Quality entry in Tools", count)
	}
	w.draft.set("Show Mods in Tools")
	keyboard(w, tcell.KeyEnter)
	if rows := w.options(); w.menu != menuContributions || len(rows) != 1 || rows[0].label != original.Name {
		t.Fatal("expected Quality in the Tools list", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if selected := w.selectedMod(); w.menu != modDetailMenu || selected == nil || selected.Path != original.Path || w.active().Pane != "chat" || w.confirm != nil {
		t.Fatal("expected management of the moved dashboard", w.menu, w.notice)
	}
	checkLocal()
}
