package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"os"
	"strings"
	"testing"
)

func TestTaskBrowserFromChat(t *testing.T) {
	for _, mode := range []string{"edit", "stale", "cancel", "missing"} {
		t.Run(mode, func(t *testing.T) {
			title := "Review API: on \"keep\""
			m, err := mod.Dashboard("Project board", []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Other", "Done"}, {title, "In progress"}}}})
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Project board", "project-board"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			request := "Show tasks on Project board"
			if mode == "missing" {
				request = "Show tasks on Missing"
			}
			w.draft.set(request)
			w.submit()
			if !w.localDashboardRequest(request) || w.confirm != nil || w.draft.text() != request {
				t.Fatal("did not keep local request")
			}
			if mode == "missing" {
				if w.menu != "" || w.notice == "" {
					t.Fatal(w.menu)
				}
				return
			}
			if w.menu != "Project tasks" || len(w.options()) != 2 {
				t.Fatal(w.menu, w.notice)
			}
			typeText(w, "progress")
			if rows := w.options(); len(rows) != 1 || rows[0].label != title || rows[0].detail != "In progress" {
				t.Fatal(rows)
			}
			if mode == "cancel" {
				keyboard(w, tcell.KeyEscape)
				if w.draft.text() != request || w.menu != "" {
					t.Fatal("lost draft")
				}
				return
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Task actions" || w.options()[0].label != "Complete task" {
				t.Fatal(w.menu, w.options())
			}
			screen := composerScreen(t, 60, 24)
			w.paint(screen)
			if !strings.Contains(screenText(screen), title) {
				t.Fatal("no selected task in action menu")
			}
			back := w.options()[len(w.options())-1].choose
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "stale" {
				if w.menu == builderMenu || w.notice == "" || w.draft.text() != request {
					t.Fatal("stale selection")
				}
				return
			}
			if w.menu != builderMenu || !e.Current() || w.confirm != nil {
				t.Fatal(w.menu, w.notice)
			}
			back()
			if w.menu != builderMenu {
				t.Fatal("stale Back closed revision")
			}
			row, err := w.mods.builder.preview.entry.Manifest.DashboardTask(title)
			if err != nil || row.Status != "Done" {
				t.Fatal(row, err)
			}
		})
	}
}
