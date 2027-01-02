package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskViewsFromChat(t *testing.T) {
	tasks := []mod.TaskSnapshot{
		{Title: "Review API", Status: "In progress"}, {Title: "Check logs", Status: "In progress"},
		{Title: "Review UX", Status: "To do"}, {Title: "Plan testing", Status: "To do"},
		{Title: "Review docs", Status: "Done"}, {Title: "Ship patch", Status: "Done"},
	}
	for _, tc := range []struct {
		request       string
		all, filtered []int
	}{
		{"Show active tasks on Desk", []int{0, 1}, []int{0}},
		{"List pending tasks on Desk", []int{2, 3}, []int{2}},
		{"Show completed tasks on Desk", []int{4, 5}, []int{4}},
		{"Show open tasks on Desk", []int{0, 1, 2, 3}, []int{0, 2}},
	} {
		t.Run(tc.request, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Desk", tasks)
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			w.attachment = "private notes"
			w.draft.set(tc.request)
			keyboard(w, tcell.KeyEnter)
			if w.menu != taskListMenu || !w.localDashboardRequest(tc.request) {
				t.Fatal("expected local task list", w.menu, w.notice)
			}
			check := func(expected []int) {
				t.Helper()
				rows := w.options()
				if w.menu != taskListMenu || len(rows) != len(expected) {
					t.Fatal("wrong task count", w.menu, len(rows))
				}
				for i, idx := range expected {
					if rows[i].label != tasks[idx].Title || rows[i].detail != tasks[idx].Status {
						t.Fatal("unexpected task", rows[i].label, rows[i].detail)
					}
				}
			}
			check(tc.all)
			typeText(w, "Review")
			check(tc.filtered)
			if len(tc.filtered) > 1 {
				keyboard(w, tcell.KeyDown)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != taskActionsMenu || w.mods.taskTitle != tasks[tc.filtered[len(tc.filtered)-1]].Title {
				t.Fatal("wrong task actions", w.menu, w.mods.taskTitle)
			}
			actions := w.options()
			if len(actions) == 0 || actions[len(actions)-1].label != "Back to tasks" {
				t.Fatal("missing Back to tasks")
			}
			for i := 1; i < len(actions); i++ {
				keyboard(w, tcell.KeyDown)
			}
			keyboard(w, tcell.KeyEnter)
			check(tc.filtered)
			if w.query.text() != "Review" || w.choice != len(tc.filtered)-1 {
				t.Fatal("lost filter or selection", w.query.text(), w.choice)
			}
			keyboard(w, tcell.KeyCtrlU)
			check(tc.all)
			keyboard(w, tcell.KeyEscape)
			if w.menu != "" || w.draft.text() != tc.request || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || !saved.Current() {
				t.Fatal("task browser changed Chat, ran work or wrote to disk")
			}
		})
	}
}
