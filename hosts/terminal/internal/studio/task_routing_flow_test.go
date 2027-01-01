package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestScopedChatWithTaskMarkerInBoardName(t *testing.T) {
	const board = "Notes about task planning"
	const request = `Ask Codex and Claude Code about completed tasks on "Notes about task planning": Summarize`
	m, err := mod.ProjectBoardWithTasks(board, []mod.TaskSnapshot{
		{Title: "Ship API", Status: "Done"},
		{Title: "Private draft", Status: "To do"},
		{Title: "Private review", Status: "In progress"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "notes", board
	w, source := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	keyboard(w, tcell.KeyF2)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}})
	w.prefs.Agent = "codex"
	w.attachment = "Private notes"
	calls := make(chan agent.Request, 2)
	w.parallel.stream = func(_ context.Context, r agent.Request, _ func(string)) error { calls <- r; return nil }
	w.draft.set(request)
	w.submit()
	f := &w.parallel.form
	if w.menu != "Ask agents" || !w.localDashboardRequest(request) || w.query.text() != "Summarize" || !f.include || !f.selected["codex"] || !f.selected["claude"] || w.confirm != nil {
		t.Fatal("expected a staged comparison for the quoted board", w.menu, w.notice)
	}
	const expected = "Task: Ship API\nStatus: Done"
	if f.context.label != "Completed tasks" || f.context.body != expected {
		t.Fatal("unexpected task selection", f.context)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, expected) || strings.Contains(w.question, "Private") || strings.Contains(w.question, board) {
		t.Fatal("incorrect scoped comparison review", w.notice)
	}
	if len(calls) != 0 || w.parallel.busy() || w.draft.text() != request || w.attachment != "Private notes" || !source.Current() {
		t.Fatal("review dispatched or changed the original request")
	}
}

func TestCorrectTaskSourceLocally(t *testing.T) {
	for _, tc := range []struct{ request, hint string }{
		{"Ask agents about completed tasks on Private:", "completed tasks"},
		{"Ask agents about active tasks: Explain", "active tasks"},
		{"Ask Codex about pending tasks on Private using workflow Gate: Explain", "pending tasks"},
		{"Ask Codex about task Build on Private using workflow Gate: Explain", "about task"},
		{"Ask\tCodex about active tasks on Private: Explain", "active tasks"},
		{"Ask agents using workflow Private about task planning: Explain", "render-only workflow"},
	} {
		t.Run(tc.request, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Build", Status: "Done"}})
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Desk", "desk"
			w, _ := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
			if !w.localDashboardRequest(tc.request) {
				t.Fatal("missed local question")
			}
			// Invalid selectors must be handled before any source or provider is resolved.
			if !w.stageAgentQuestion(tc.request) || !strings.Contains(w.notice, tc.hint) || strings.Contains(w.notice, "Private") {
				t.Error(w.notice)
			}
		})
	}
}
