package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBrowseDashboardRows(t *testing.T) {
	for _, mode := range []string{"read", "stale", "empty"} {
		t.Run(mode, func(t *testing.T) {
			table := mod.Component{Kind: "table", Label: "Releases", Columns: []string{"Name", "Notes"}, Rows: [][]string{{"One", "First"}}}
			other := table
			other.Rows = [][]string{{"Two", strings.Repeat("Long ", 25) + "Éclair"}}
			view := []mod.Component{table, other}
			if mode == "empty" {
				view = []mod.Component{{Kind: "text", Value: "No rows"}}
			}
			m, err := mod.Dashboard("Delivery", view)
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Delivery", "delivery"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			const request = "Search tables on Delivery"
			w.draft.set(request)
			w.attachment = "private notes"
			w.submit()
			if !w.localDashboardRequest(request) || w.draft.text() != request || w.confirm != nil || w.busy != "" {
				t.Fatal("expected local browse")
			}
			if mode == "empty" {
				if w.menu != "" || w.notice == "" {
					t.Fatal("missing empty notice")
				}
				return
			}
			rows := w.options()
			if w.menu != "Table search" || len(rows) != 2 || rows[0].detail == rows[1].detail {
				t.Fatal("ambiguous tables", w.menu, w.notice, rows)
			}
			typeText(w, "écl")
			if rows = w.options(); len(rows) != 1 || !strings.Contains(rows[0].label, "Éclair") {
				t.Fatal("last column search", rows)
			}
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "stale" {
				if w.menu == "Table record" || w.notice == "" {
					t.Fatal("opened changed record")
				}
				return
			}
			if w.menu != "Table record" {
				t.Fatal(w.menu, w.notice)
			}
			screen := composerScreen(t, 40, 14)
			w.paint(screen)
			if !strings.Contains(screenText(screen), "Name · Two") {
				t.Fatal(screenText(screen))
			}
			keyboard(w, tcell.KeyPgDn)
			w.paint(screen)
			if !strings.Contains(screenText(screen), "Éclair") {
				t.Fatal(screenText(screen))
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != "Table search" || w.query.text() != "écl" || len(w.options()) != 1 {
				t.Fatal("lost filter", w.menu)
			}
			keyboard(w, tcell.KeyEscape)
			if w.draft.text() != request || w.attachment != "private notes" || w.menu != "" {
				t.Fatal("changed chat state")
			}
		})
	}
}

func TestTableRecordPageFitsViewport(t *testing.T) {
	w := fixture(t)
	w.menuAt("Table record")
	w.mods.tables = &tableSearch{tables: []mod.TableSnapshot{{Columns: []string{"Content"}, Rows: [][]string{{strings.Repeat("ab ", 500)}}}}}
	s := composerScreen(t, 46, 30)
	w.paint(s)
	expected := w.menuBox(painter{s, defaults().palette(), 46, 30}).h - 3
	keyboard(w, tcell.KeyPgDn)
	if w.scroll != expected {
		t.Fatal("wrong page height", w.scroll, expected)
	}
}
