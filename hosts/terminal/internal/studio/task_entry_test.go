package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestQuickTaskEntry(t *testing.T) {
	for _, mode := range []string{"first", "next", "duplicate", "stale", "cancel", "back"} {
		t.Run(mode, func(t *testing.T) {
			view := []mod.Component{{Kind: "text", Value: "Release"}}
			if mode != "first" {
				view = append(view, mod.Component{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review API", "Done"}}})
			}
			m, err := mod.Dashboard("Release", view)
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Release", "release"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			const request = "Show tasks on Release"
			w.draft.set(request)
			w.submit()
			if mode != "first" {
				if mode == "back" {
					keyboard(w, tcell.KeyEnter)
					w.options()[len(w.options())-1].choose()
				}
				typeText(w, "unmatched")
				keyboard(w, tcell.KeyTab)
			}
			if w.menu != "New project task" || w.query.text() != "" || w.input == nil {
				t.Fatal(w.menu, w.notice)
			}
			if mode == "cancel" {
				keyboard(w, tcell.KeyEscape)
				if w.menu != "" || w.draft.text() != request {
					t.Fatal("lost draft")
				}
				return
			}
			if mode == "duplicate" {
				typeText(w, "Review API")
				keyboard(w, tcell.KeyEnter)
				if w.menu != "New project task" || w.query.text() != "Review API" || w.notice == "" {
					t.Fatal("cannot correct duplicate", w.menu, w.notice)
				}
				w.query.set("")
			}
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			const title = "Check: @file and /run"
			typeText(w, title)
			keyboard(w, tcell.KeyEnter)
			if mode == "stale" {
				if w.menu == builderMenu || w.notice == "" || w.draft.text() != request {
					t.Fatal("stale edit")
				}
				return
			}
			if w.menu != builderMenu || !e.Current() || w.confirm != nil || w.draft.text() != "" {
				t.Fatal(w.menu, w.notice)
			}
			row, err := w.mods.builder.preview.entry.Manifest.DashboardTask(title)
			if err != nil || row.Status != "To do" {
				t.Fatal(row, err)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if _, err := w.mods.builder.preview.entry.Manifest.DashboardTask(title); err == nil {
				t.Fatal("undo failed")
			}
		})
	}
}
