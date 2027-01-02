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

func TestTaskScopeFromChat(t *testing.T) {
	scopes := []struct{ scope, label, title, status string }{
		{"completed", "Completed tasks", "API shipped", "Done"},
		{"active", "Active tasks", "Audit logging", "In progress"},
		{"pending", "Pending tasks", "Draft spec", "To do"},
	}
	var tasks []mod.TaskSnapshot
	for _, s := range scopes {
		tasks = append(tasks, mod.TaskSnapshot{Title: s.title, Status: s.status})
	}
	for _, s := range scopes {
		t.Run(s.scope, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Project board", tasks)
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "project-board", "Project board"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			keyboard(w, tcell.KeyF2)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}})
			w.prefs.Agent = "codex"
			w.attachment = "private notes"
			calls := make(chan agent.Request, 2)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
			request := "Ask Codex and Claude Code about " + s.scope + " tasks on Project board: Summarize"
			w.draft.set(request)
			w.submit()
			f := &w.parallel.form
			if w.menu != "Ask agents" || !w.localDashboardRequest(request) || w.query.text() != "Summarize" || !f.include || f.context.label != s.label || !f.selected["codex"] || !f.selected["claude"] || w.confirm != nil || len(calls) != 0 {
				t.Fatal("expected reviewed two-agent question with "+s.label, w.menu, w.notice, f.context.label)
			}
			if f.context.body != "Task: "+s.title+"\nStatus: "+s.status {
				t.Fatal("unexpected task context", f.context.body)
			}
			keyboard(w, tcell.KeyBacktab)
			typeText(w, " ")
			if f.include {
				t.Fatal("task context must be optional")
			}
			typeText(w, " ")
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, s.title) || !strings.Contains(w.question, s.status) || strings.Contains(w.question, "private notes") || len(calls) != 0 {
				t.Fatal("missing scoped send review", w.notice)
			}
			for _, other := range scopes {
				if other != s && strings.Contains(w.question, other.title) {
					t.Fatal("review included unrelated task", other.title)
				}
			}
			if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
				t.Fatal(err)
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			if len(calls) != 0 || w.draft.text() != request || w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" {
				t.Fatal("stale board dispatched or consumed Chat", w.notice)
			}
		})
	}
}
