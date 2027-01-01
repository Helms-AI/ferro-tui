package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMarkedOrderGuards(t *testing.T) {
	w, e := workflowLookupFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.ModDirectory = t.TempDir()
	for _, item := range []struct{ id, name string }{{"second", "Release gate"}, {"unused", "Daily summary"}} {
		m := e.Manifest
		m.ID, m.Name = item.id, item.name
		if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 3 {
		t.Fatal("missing workflow fixtures", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	const request = "Build a workflow dashboard"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != launcherMenu || len(w.options()) != 3 {
		t.Fatal("missing workflow launcher", w.menu, w.notice)
	}
	for _, id := range []string{"second", "brief"} {
		typeText(w, id)
		keyboard(w, tcell.KeyTab)
		keyboard(w, tcell.KeyCtrlU)
	}
	const filter = "no matching workflow"
	typeText(w, filter)
	if len(w.options()) != 0 || len(w.mods.launcher.marked) != 2 {
		t.Fatal("expected hidden selections")
	}
	keyboard(w, tcell.KeyCtrlR)
	check := func(choice int) {
		t.Helper()
		rows := w.options()
		marked := w.mods.launcher.marked
		if len(rows) != 2 || w.choice != choice || !strings.Contains(rows[0].label, "Release gate") || !strings.Contains(rows[1].label, "Weekly Review") || len(marked) != 2 || marked[0].id != "second" || marked[1].id != "brief" {
			t.Fatal("expected only marked workflows in mark order", w.menu, w.query.text(), w.choice, w.notice)
		}
	}
	check(0)
	keyboard(w, tcell.KeyLeft)
	check(0)
	keyboard(w, tcell.KeyDown)
	check(1)
	keyboard(w, tcell.KeyRight)
	check(1)
	keyboard(w, tcell.KeyTab)
	if rows := w.options(); len(rows) != 1 || w.choice != 0 || !strings.Contains(rows[0].label, "Release gate") || len(w.mods.launcher.marked) != 1 {
		t.Fatal("expected first workflow after removing last row", w.menu, w.choice, w.notice)
	}
	keyboard(w, tcell.KeyTab)
	if w.menu != launcherMenu || w.query.text() != filter || len(w.options()) != 0 || len(w.mods.launcher.marked) != 0 {
		t.Fatal("lost previous empty search", w.menu, w.query.text(), w.notice)
	}
	keyboard(w, tcell.KeyCtrlU)
	if len(w.options()) != 3 {
		t.Fatal("lost workflow list")
	}
	for _, row := range w.options() {
		if strings.Contains(row.label, "✓") {
			t.Fatal("stale mark after review", row.label)
		}
	}
	for _, entry := range entries {
		if !entry.Current() {
			t.Fatal("review changed a workflow", entry.ID)
		}
	}
	files, err := os.ReadDir(w.prefs.ModDirectory)
	b := &w.mods.builder
	if err != nil || len(files) != 0 || len(w.mods.entries) != 3 || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || b.history.Revision() != 0 || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("review wrote, staged or dispatched work", err, w.notice)
	}
}
