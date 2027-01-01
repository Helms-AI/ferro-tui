package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestRestoreScopedTaskList(t *testing.T) {
	for _, mode := range []string{"current", "board", "draft", "origin", "none"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{
				{Title: "Review API", Status: "To do"},
				{Title: "Review labels", Status: "Done"},
				{Title: "Review docs", Status: "In progress"},
				{Title: "Deploy", Status: "To do"},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			w.draft.set("Show open tasks on Desk")
			w.submit()
			if w.menu != taskListMenu {
				t.Fatal("missing task list", w.notice)
			}
			typeText(w, "review")
			keyboard(w, tcell.KeyDown)
			if len(w.options()) != 2 || w.choice != 1 {
				t.Fatal("expected filtered selection")
			}
			back := &taskReturn{target: w.mods.taskTarget, filter: w.query.text(), choice: w.choice}
			old := w.options()[1].choose
			w.menuAt("Ask agents")
			w.notice = ""
			switch mode {
			case "board":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "draft":
				w.draft.set("unfinished")
			case "origin":
				w.layout, w.focus = node{Pane: "output"}, 0
			case "none":
				back = nil
			}
			draft := w.draft.text()
			restored := w.restoreTaskList(back)
			if w.draft.text() != draft || w.confirm != nil || w.busy != "" {
				t.Fatal("unexpected side effect")
			}
			if mode != "current" {
				if restored || w.menu != "Ask agents" || (mode != "none" && w.notice == "") || (mode == "none" && w.notice != "") {
					t.Fatal("invalid return", w.menu, w.notice)
				}
				return
			}
			if !restored || w.menu != taskListMenu || w.query.text() != "review" || w.choice != 1 || w.mods.taskTarget.scope != mod.TasksOpen || len(w.options()) != 2 || w.options()[1].label != "Review docs" {
				t.Fatal("lost filtered selection", w.menu, w.notice)
			}
			old()
			if w.menu != taskListMenu {
				t.Fatal("stale callback remained active")
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != taskActionsMenu || w.mods.taskTitle != "Review docs" {
				t.Fatal("incorrect restored selection", w.notice)
			}
		})
	}
}
