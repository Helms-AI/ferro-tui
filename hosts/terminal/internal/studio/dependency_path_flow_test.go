package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyPathFlow(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	for _, item := range []struct{ name, id, first, second string }{
		{"Desk", "desk", "workflow:overview", "dashboard:release-room"},
		{"Release board", "release-room", "workflow:daily", "workflow:release-gate"},
	} {
		m, err := mod.Dashboard(item.name, []mod.Component{{Kind: "navigate", Value: item.first}, {Kind: "navigate", Value: item.second}})
		if err != nil {
			t.Fatal(err)
		}
		m.Name, m.ID = item.name, item.id
		if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	const request = "Show dependencies for dashboard Desk"
	w.draft.set(request)
	w.attachment = "private attachment"
	keyboard(w, tcell.KeyEnter)
	check := func(query, status string) {
		t.Helper()
		rows := w.options()
		if w.menu != "Dashboard dependencies" || w.query.text() != query || len(rows) != 1 || w.choice != 0 || !strings.Contains(rows[0].label, query) || !strings.Contains(rows[0].detail, status) {
			t.Fatal("expected filtered dependency", query, status, w.menu, w.query.text(), w.notice)
		}
	}
	typeText(w, "release-room")
	check("release-room", "Ready")
	keyboard(w, tcell.KeyTab)
	if rows := w.options(); w.menu != "Dashboard dependencies" || w.query.text() != "" || len(rows) != 2 || !strings.Contains(rows[1].label, "release-gate") {
		t.Fatal("expected linked dashboard dependencies with cleared search", w.menu, w.query.text(), w.notice)
	}
	typeText(w, "release-gate")
	check("release-gate", "Missing")
	keyboard(w, tcell.KeyEnter)
	if rows := w.options(); w.menu != "Used by dashboards" || len(rows) != 1 || rows[0].label != "Release board" {
		t.Fatal("expected only the direct caller of the missing workflow", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	check("release-gate", "Missing")
	keyboard(w, tcell.KeyEscape)
	check("release-room", "Ready")
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.active().Pane != "chat" || w.draft.text() != request || w.attachment != "private attachment" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" {
		t.Fatal("expected unchanged Chat without dispatch", w.menu, w.notice)
	}
}
