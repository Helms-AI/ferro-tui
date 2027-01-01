package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"os"
	"testing"
)

func TestTableLinkScope(t *testing.T) {
	for _, mode := range []string{"open", "empty", "stale"} {
		t.Run(mode, func(t *testing.T) {
			components := []mod.Component{{Kind: "navigate", Value: "tables.local"}}
			if mode != "empty" {
				components = append(components, mod.Component{Kind: "table", Columns: []string{"Service", "Team"}, Rows: [][]string{{"Billing", "Core"}}})
			}
			m, err := mod.Dashboard("Delivery", components)
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "delivery", "Delivery"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.draft.set("private draft")
			w.attachment = "private notes"
			screen := composerScreen(t, 56, 18)
			w.paint(screen)
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "open" {
				if w.menu != tableSearchMenu || w.query.text() != "" {
					t.Fatal("link unavailable", w.menu, w.notice)
				}
				typeText(w, "core")
				if rows := w.options(); len(rows) != 1 || rows[0].label != "Core" {
					t.Fatal(rows)
				}
				keyboard(w, tcell.KeyEnter)
				if w.menu != tableRecordMenu {
					t.Fatal(w.menu, w.notice)
				}
				keyboard(w, tcell.KeyEscape)
				keyboard(w, tcell.KeyEscape)
			} else if w.menu != "" || w.notice == "" {
				t.Fatal(w.menu, w.notice)
			}
			if w.confirm != nil || w.busy != "" || w.attachment != "private notes" || w.draft.text() != "private draft" || w.menu != "" {
				t.Fatal("side effects")
			}
		})
	}
}
