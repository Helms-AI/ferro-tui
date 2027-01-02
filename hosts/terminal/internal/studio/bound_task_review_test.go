package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBoundTaskReview(t *testing.T) {
	for _, mode := range []string{"filtered", "single"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Desk", []mod.Component{
				{Kind: "navigate", Value: "tasks.open"},
				{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{
					{"Review API", "In progress"}, {"Review archive", "Done"}, {"Draft migration", "To do"}, {"Review UI", "To do"},
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)

			w.layout, w.focus = node{Pane: "status"}, 0
			w.prefs.Panes = map[string]paneBinding{"status": {Dashboard: saved.ID, Path: saved.Path}}
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
			w.prefs.Agent = "codex"
			calls := make(chan agent.Request, 2)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }

			const request = "unrelated draft"
			w.draft.set(request)
			w.attachment = "private notes"
			w.paint(composerScreen(t, 100, 28))
			if w.boundDashboard(w.active()) == nil {
				t.Fatal("missing status dashboard")
			}
			keyboard(w, tcell.KeyEnter)
			typeText(w, "Review")
			if rows := w.options(); w.menu != taskListMenu || len(rows) != 2 || rows[0].label != "Review API" || rows[1].label != "Review UI" {
				t.Fatal("missing filtered open tasks", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyDown)

			want := "Task: Review UI\nStatus: To do"
			if mode == "filtered" {
				want = "Task: Review API\nStatus: In progress\n\n" + want
				keyboard(w, tcell.KeyCtrlK)
			} else {
				keyboard(w, tcell.KeyEnter)
				if w.menu != taskActionsMenu || w.mods.taskTitle != "Review UI" {
					t.Fatal("expected selected task actions", w.menu, w.notice)
				}
				for i, option := range w.options() {
					if option.label == "Ask agents" {
						w.choice = i
						keyboard(w, tcell.KeyEnter)
						break
					}
				}
			}
			f := &w.parallel.form
			if w.menu != "Ask agents" || f.context.body != want || !f.include || w.confirm != nil || w.query.text() != "" || len(calls) != 0 {
				t.Fatal("expected unsent task-only comparison", w.menu, w.notice, f.context.body)
			}
			const question = "Prioritize these"
			typeText(w, question)
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, question) || !strings.Contains(w.question, "Review UI") {
				t.Fatal("expected a scoped send preview", w.menu, w.notice)
			}

			for _, excluded := range []string{request, w.attachment, saved.Path, "Review archive", "Draft migration"} {
				if strings.Contains(w.question, excluded) {
					t.Fatal("unrelated context in preview", excluded)
				}
			}
			if strings.Contains(w.question, "Review API") != (mode == "filtered") {
				t.Fatal("incorrect task selection in preview")
			}
			keyboard(w, tcell.KeyEscape)
			if w.confirm != nil || w.menu != "Ask agents" || w.query.text() != question || len(calls) != 0 {
				t.Fatal("cancel preview should return to the question", w.menu, w.query.text(), w.notice)
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != taskListMenu || w.query.text() != "Review" || w.choice != 1 || w.mods.taskTarget.scope != mod.TasksOpen {
				t.Fatal("cancel comparison lost the scoped list, filter or selection", w.menu, w.query.text(), w.choice, w.notice)
			}
			if rows := w.options(); len(rows) != 2 || rows[0].label != "Review API" || rows[1].label != "Review UI" {
				t.Fatal("filtered open tasks changed on return")
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != "" || w.active().Pane != "status" || w.boundDashboard(w.active()) == nil || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(calls) != 0 || len(w.history) != 0 || len(w.runs.latest) != 0 || !saved.Current() {
				t.Fatal("cancel changed Chat, dispatched work or wrote to disk", w.menu, w.notice)
			}
		})
	}
}
