package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskReturnFromComparisonPreview(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{
		{Title: "Review API", Status: "In progress"},
		{Title: "Review archive", Status: "Done"},
		{Title: "Draft migration", Status: "To do"},
		{Title: "Review UI", Status: "To do"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	keyboard(w, tcell.KeyF2)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}})
	w.prefs.Agent = "codex"
	calls := make(chan agent.Request, 2)
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
	const request = "Show open tasks on Desk"
	w.draft.set(request)
	w.attachment = "private notes"
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Review")
	if rows := w.options(); w.menu != taskListMenu || len(rows) != 2 || rows[0].label != "Review API" || rows[1].label != "Review UI" {
		t.Fatal("missing filtered open tasks", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyCtrlK)
	f := &w.parallel.form
	if w.menu != "Ask agents" || f.context.label != "Selected tasks" || !f.include || w.confirm != nil || len(calls) != 0 {
		t.Fatal("expected unsent Selected tasks context", w.menu, w.notice, f.context.label)
	}
	const question = "Prioritize these"
	typeText(w, question)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, question) || !strings.Contains(w.question, "Review UI") {
		t.Fatal("expected a scoped send preview", w.menu, w.notice)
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
	keyboard(w, tcell.KeyCtrlU)
	if rows := w.options(); len(rows) != 3 || rows[1].label != "Draft migration" {
		t.Fatal("clearing the filter should still show only open tasks")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.active().Pane != "chat" || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(calls) != 0 || len(w.history) != 0 || len(w.runs.latest) != 0 || !saved.Current() {
		t.Fatal("cancel changed Chat, dispatched work or wrote to disk", w.menu, w.notice)
	}
}
