package studio

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestAskAgentsFromFilteredTaskView(t *testing.T) {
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
	keyboard(w, tcell.KeyCtrlK)
	f := &w.parallel.form
	if w.menu != "Ask agents" || f.context.label != "Selected tasks" || !f.include || w.confirm != nil || len(calls) != 0 {
		t.Fatal("expected unsent Selected tasks context", w.menu, w.notice, f.context.label)
	}
	const body = "Task: Review API\nStatus: In progress\n\nTask: Review UI\nStatus: To do"
	if f.context.body != body {
		t.Fatal("context must include only filtered titles and statuses", f.context.body)
	}
	typeText(w, "Prioritize these")
	keyboard(w, tcell.KeyBacktab)
	typeText(w, " ")
	if f.include {
		t.Fatal("context must be optional")
	}
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, "Prioritize these") || !strings.Contains(w.question, body) || len(calls) != 0 {
		t.Fatal("expected a scoped review before sending", w.question, w.notice)
	}
	for _, excluded := range []string{"Review archive", "Draft migration", request, w.attachment, saved.Path} {
		if strings.Contains(w.question, excluded) {
			t.Fatal("review included unrelated context", excluded)
		}
	}
	if err := os.WriteFile(saved.Path, []byte(saved.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	if len(calls) != 0 || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || len(w.history) != 0 {
		t.Fatal("stale review dispatched or consumed Chat", w.notice)
	}
}
