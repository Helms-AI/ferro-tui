package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMarkedReviewReturn(t *testing.T) {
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
	typeText(w, "migration")
	keyboard(w, tcell.KeyCtrlT)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Review")
	keyboard(w, tcell.KeyDown)
	checkSearch := func() {
		t.Helper()
		rows := w.options()
		if w.menu != taskListMenu || w.mods.taskTarget.scope != mod.TasksOpen || w.query.text() != "Review" || w.choice != 1 || len(rows) != 2 || rows[1].label != "Review UI" {
			t.Fatal("lost scoped search or selected task", w.menu, w.query.text(), w.choice, w.notice)
		}
	}
	checkMarked := func() {
		t.Helper()
		rows := w.options()
		if w.menu != taskListMenu || w.mods.taskTarget.scope != mod.TasksOpen || w.choice != 0 || len(rows) != 1 || rows[0].label != "Draft migration" {
			t.Fatal("expected only the marked task from the other search", w.menu, w.query.text(), w.choice, w.notice)
		}
	}
	checkSearch()
	keyboard(w, tcell.KeyCtrlG)
	checkMarked()
	keyboard(w, tcell.KeyCtrlK)
	const body = "Task: Draft migration\nStatus: To do"
	f := &w.parallel.form
	if w.menu != "Ask agents" || !f.include || f.context.label != "Selected tasks" || f.context.body != body || w.confirm != nil {
		t.Fatal("unexpected task context", w.menu, f.context.body)
	}
	typeText(w, "Prioritize this")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, body) || strings.Contains(w.question, "Review API") || strings.Contains(w.question, "Review UI") || strings.Contains(w.question, "Review archive") || strings.Contains(w.question, w.attachment) {
		t.Fatal("expected marked-only approval", w.question)
	}
	keyboard(w, tcell.KeyEsc)
	if w.menu != "Ask agents" || w.confirm != nil {
		t.Fatal("cancel did not restore editor", w.menu)
	}
	keyboard(w, tcell.KeyEsc)
	checkMarked()
	keyboard(w, tcell.KeyCtrlG)
	checkSearch()
	keyboard(w, tcell.KeyCtrlG)
	checkMarked()
	keyboard(w, tcell.KeyCtrlT)
	checkSearch()
	if w.mods.taskTarget.marks != 0 || w.draft.text() != request || w.attachment != "private notes" || len(calls) != 0 || w.busy != "" || w.parallel.busy() || len(w.history) != 0 || !saved.Current() {
		t.Fatal("unexpected marks, dispatch or changes to Chat or board", w.notice)
	}
}
