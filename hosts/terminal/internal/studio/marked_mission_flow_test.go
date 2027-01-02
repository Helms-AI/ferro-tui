package studio

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMarkedMissionFlow(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{
		{Kind: "navigate", Value: "tasks.open"},
		{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{
			{"Review API", "In progress"}, {"Review archive", "Done"}, {"Review UI", "To do"}, {"Draft migration", "To do"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}})
	w.prefs.Agent = "codex"
	var calls atomic.Int32
	w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
	w.draft.set("private draft")
	w.attachment = "private notes"
	w.history = []turn{{who: "You", body: "private history"}}
	screen := composerScreen(t, 110, 32)
	w.paint(screen)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "migration")
	keyboard(w, tcell.KeyCtrlT)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Review")
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyCtrlT)
	checkList := func() {
		t.Helper()
		rows := w.options()
		if w.menu != taskListMenu || w.mods.taskTarget.scope != mod.TasksOpen || w.query.text() != "Review" || w.choice != 1 || len(rows) != 2 || rows[1].label != "Review UI" || w.mods.taskTarget.marks != mod.TaskMarks(0).Toggle(1).Toggle(2) {
			t.Fatal("expected both marks, Review filter and UI selection", w.menu, w.notice, w.choice)
		}
	}
	checkList()
	keyboard(w, tcell.KeyCtrlL)
	const body = "Task: Review UI\nStatus: To do\n\nTask: Draft migration\nStatus: To do"
	const prompt = missionBrief + taskMissionObjective
	f := w.parallel.form
	if w.menu != "Ask agents" || !f.include || f.context.body != body || w.query.text() != prompt || w.confirm != nil || calls.Load() != 0 {
		t.Fatal("expected an unsent mission with only marked tasks in board order", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, prompt) || !strings.Contains(w.question, body) || strings.Contains(w.question, "private") || strings.Contains(w.question, "Review API") || strings.Contains(w.question, "Review archive") || calls.Load() != 0 {
		t.Fatal("expected isolated mission approval", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "Ask agents" || w.confirm != nil || w.query.text() != prompt || w.parallel.form.context.body != body {
		t.Fatal("approval cancellation lost the mission")
	}
	keyboard(w, tcell.KeyEscape)
	checkList()
	if calls.Load() != 0 || w.parallel.busy() || w.busy != "" || w.draft.text() != "private draft" || w.attachment != "private notes" || len(w.history) != 1 || !saved.Current() {
		t.Fatal("cancellation changed private context, sent a request or modified Desk")
	}
}
