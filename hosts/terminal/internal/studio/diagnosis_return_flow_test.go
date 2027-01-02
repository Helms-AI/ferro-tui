package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDiagnosisReturnToFilteredUsage(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	for _, item := range []struct{ name, id string }{{"Desk", "release-desk"}, {"Checks", "release-checks"}, {"Other", "other"}} {
		board, err := mod.Dashboard(item.name, []mod.Component{{Kind: "navigate", Value: "workflow:lost"}})
		if err != nil {
			t.Fatal(err)
		}
		board.ID, board.Name = item.id, item.name
		if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	const request = "Which dashboards use workflow lost?"
	w.attachment = "private notes"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != dashboardUsageMenu || len(w.options()) != 3 {
		t.Fatal("missing usage list", w.menu, w.notice)
	}
	typeText(w, "release-")
	keyboard(w, tcell.KeyDown)
	rows := w.options()
	if w.choice != 1 || len(rows) != 2 {
		t.Fatal("expected second filtered dashboard")
	}
	selected := rows[1].label
	keyboard(w, tcell.KeyEnter)
	if w.menu != diagnosisMenu || w.mods.diagnosis.name != selected {
		t.Fatal("wrong diagnosis", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != dashboardUsageMenu || w.query.text() != "release-" || w.choice != 1 || len(w.options()) != 2 || w.options()[1].label != selected {
		t.Fatal("lost filtered usage selection", w.menu, w.query.text(), w.choice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.active().Pane != "chat" || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || len(w.history) != 0 {
		t.Fatal("expected original Chat draft and attachment", w.menu, w.notice)
	}
	w.draft.set("Diagnose Mod Desk")
	keyboard(w, tcell.KeyEnter)
	if w.menu != diagnosisMenu {
		t.Fatal("missing direct diagnosis")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.active().Pane != "chat" {
		t.Fatal("direct diagnosis reopened the earlier list", w.menu)
	}
}

func TestDirectDiagnosisReturnsToChat(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	w.draft.set("Diagnose Mod Quality")
	keyboard(w, tcell.KeyEnter)
	if w.menu != diagnosisMenu {
		t.Fatal("expected direct diagnosis", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.active().Pane != "chat" {
		t.Fatal("expected Chat", w.menu)
	}
}
