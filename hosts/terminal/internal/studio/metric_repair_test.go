package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMetricRepair(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	for id, view := range map[string][]mod.Component{
		"pulse":   {{Kind: "metric", Binding: string(lastTest)}},
		"summary": {{Kind: "metrics", Value: "dashboard:quality"}, {Kind: "navigate", Value: "dashboard:pulse"}},
	} {
		m, err := mod.Dashboard(id, view)
		if err != nil {
			t.Fatal(err)
		}
		m.Name, m.ID = id, id
		if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.draft.set("Diagnose Mod summary")
	w.submit()
	typeText(w, "r")
	if rows := w.options(); w.menu != repairMenu || len(rows) != 1 || !strings.Contains(rows[0].label, "quality") || rows[0].detail != "No metrics" {
		t.Fatal("missing metric repair", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if rows := w.options(); w.menu != replacementMenu || len(rows) != 1 || rows[0].label != "pulse" {
		t.Fatal("wrong replacements", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.history.Revision() != 2 || w.confirm != nil || w.busy != "" {
		t.Fatal(w.menu, w.notice)
	}
	view := b.preview.entry.View
	if view[0].Value != "dashboard:pulse" || view[1].Kind != "navigate" || view[1].Value != "dashboard:pulse" {
		t.Fatal(view)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if b.preview.entry.View[0].Value != "dashboard:quality" || !w.modNamed("summary").Current() {
		t.Fatal("undo or file changed")
	}
}
