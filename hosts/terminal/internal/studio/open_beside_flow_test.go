package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestOpenWorkflowBelowChatFromNamedLayout(t *testing.T) {
	w, daily := withMod(t, modWizard{name: "Daily", menu: "Team"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.agents = nil
	w.layout, w.focus = node{Pane: "chat"}, 0
	const name = "Morning desk"
	w.saveAs(name)
	if w.name != name {
		t.Fatal("missing named layout", w.notice)
	}
	screen := composerScreen(t, 160, 44)
	w.paint(screen)
	chat := w.active().local()
	const request = "Open workflow Daily below Chat"
	w.draft.set(request)
	w.attachment = "private notes"
	checkLocal := func() {
		t.Helper()
		prefs, err := loadSettings(w.config)
		if err != nil || w.prefs.Layouts[name].Pane != "chat" || prefs.Layouts[name].Pane != "chat" {
			t.Fatal("placement overwrote the saved layout", err)
		}
		if w.active().state != chat || w.active().Pane != "chat" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.chat.queue) != 0 || w.parallel.busy() || len(w.runs.latest) != 0 || w.mods.forms[daily.ID].result != "" || !daily.Current() {
			t.Fatal("lost Chat focus or context, changed the form or dispatched work", w.notice)
		}
	}
	preview := func() {
		t.Helper()
		keyboard(w, tcell.KeyEnter)
		w.paint(screen)
		if w.layout.Pane != "chat" || w.name != name || !w.localDashboardRequest(request) || !strings.Contains(screenText(screen), "Enter Place") {
			t.Fatal("expected a local placement preview before opening Daily", w.menu, w.notice)
		}
		checkLocal()
	}
	preview()
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != request || w.layout.Pane != "chat" || w.name != name || w.pointer.dock != nil {
		t.Fatal("cancel changed layout or lost the original draft")
	}
	checkLocal()
	preview()
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	if w.draft.text() != "" || w.layout.Split != "column" || w.active() != w.layout.A || w.layout.B.Pane != "mod" || w.layout.B.Mod != daily.ID || len(w.frame.panes) != 2 {
		t.Fatal("expected focused Chat above the standalone Daily form", w.notice)
	}
	checkLocal()
	typeText(w, "Undo the last Chat move")
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "" || w.layout.Pane != "chat" || w.name != name || w.focus != 0 || w.layoutEdited {
		t.Fatal("undo did not restore the original named layout", w.name, w.notice)
	}
	checkLocal()
}
