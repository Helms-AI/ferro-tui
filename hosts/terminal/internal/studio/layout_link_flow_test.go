package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestLayoutLinkFlow(t *testing.T) {
	m, err := mod.Dashboard("Workspace", []mod.Component{{Kind: "navigate", Value: "layouts.saved"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "workspace", "Workspace"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.agents = nil
	w.prefs.Agent = "offline"
	w.prefs.Layouts["A Project"] = node{Pane: "tools"}
	w.prefs.Layouts["Project"] = node{Pane: "chat"}
	w.draft.set("private unsent draft")
	w.attachment = "private attachment"
	before := w.name
	screen := composerScreen(t, 110, 32)
	w.paint(screen)
	check := func() {
		t.Helper()
		if !saved.Current() || w.draft.text() != "private unsent draft" || w.attachment != "private attachment" || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("unexpected dashboard change, Chat change or dispatch", w.notice)
		}
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Saved layouts" || w.confirm != nil {
		t.Fatal("expected saved layouts picker", w.menu, w.notice)
	}
	typeText(w, "Project")
	keyboard(w, tcell.KeyDown)
	selected := func() {
		t.Helper()
		rows := w.options()
		if w.menu != "Saved layouts" || w.query.text() != "Project" || w.choice != 1 || len(rows) < 2 || rows[w.choice].label != "Project" || w.name != before || w.confirm != nil {
			t.Fatal("expected Project selected in filtered layouts", w.menu, w.query.text(), w.choice, w.notice)
		}
		check()
	}
	selected()
	keyboard(w, tcell.KeyTab)
	w.paint(screen)
	if w.menu != "Layout preview" || w.name != before || w.confirm != nil || strings.Contains(screenText(screen), "private") {
		t.Fatal("expected inert layout preview", w.menu, w.notice)
	}
	check()
	keyboard(w, tcell.KeyEsc)
	selected()
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil {
		if !strings.Contains(w.question, "Discard this unsaved layout to open Project?") || w.name != before {
			t.Fatal("unexpected confirmation", w.question)
		}
		check()
		typeText(w, "y")
	}
	if w.menu != "" || w.name != "Project" || w.layout.Pane != "chat" || w.confirm != nil {
		t.Fatal("expected Project layout", w.name, w.menu, w.notice)
	}
	check()
}
