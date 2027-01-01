package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestSearchTablesWithFilter(t *testing.T) {
	table := mod.Component{Kind: "table", Label: "Services", Columns: []string{"Name", "Owner"}, Rows: [][]string{{"API", "Web"}, {"API Docs", "web"}, {"Data", "Web"}}}
	m, err := mod.Dashboard("Release", []mod.Component{table, table})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "release", "Release"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	keyboard(w, tcell.KeyF2)
	w.draft.set("Search tables on Release")
	w.submit()
	typeText(w, "api")
	if len(w.options()) != 4 {
		t.Fatal(w.menu, w.notice)
	}
	old := w.options()[1].choose
	keyboard(w, tcell.KeyTab)
	if w.menu != tableColumnMenu || len(w.options()) != 4 {
		t.Fatal("missing column filter", w.menu)
	}
	typeText(w, "owner")
	if rows := w.options(); len(rows) != 2 || rows[0].detail == rows[1].detail {
		t.Fatal("indistinct columns", rows)
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if w.menu != tableValueMenu || len(w.options()) != 2 {
		t.Fatal(w.menu)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != tableColumnMenu || w.choice != 1 || w.query.text() != "owner" {
		t.Fatal("lost column filter")
	}
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	if w.menu != tableSearchMenu || w.query.text() != "api" || len(w.options()) != 1 || w.mods.tables.facetLabel == "" {
		t.Fatal(w.menu, w.options())
	}
	old()
	if w.menu != tableSearchMenu {
		t.Fatal("old row still active")
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != tableRecordMenu || w.mods.tables.table != 1 || w.mods.tables.row != 0 {
		t.Fatal("incorrect match")
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyTab)
	if w.options()[0].label != "Clear filter" {
		t.Fatal(w.options())
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != tableSearchMenu || w.query.text() != "api" || len(w.options()) != 4 || w.mods.tables.facetLabel != "" || !e.Current() {
		t.Fatal("failed clear")
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyEscape)
	if w.menu != tableSearchMenu || w.query.text() != "api" {
		t.Fatal("lost query")
	}
}
