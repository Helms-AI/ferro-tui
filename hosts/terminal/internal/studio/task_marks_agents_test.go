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

func TestTaskMarksAgents(t *testing.T) {
	for _, mode := range []string{"return", "approve", "changed board"} {
		t.Run(mode, func(t *testing.T) {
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
			if w.menu != taskListMenu || len(w.options()) != 1 {
				t.Fatal("missing migration task", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyCtrlT)
			keyboard(w, tcell.KeyCtrlU)
			typeText(w, "Review")
			if len(w.options()) != 2 || w.choice != 0 {
				t.Fatal("missing scoped review tasks", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyCtrlT)
			if w.choice == 0 {
				keyboard(w, tcell.KeyDown)
			}
			const body = "Task: Review API\nStatus: In progress\n\nTask: Draft migration\nStatus: To do"
			ask := func() {
				t.Helper()
				keyboard(w, tcell.KeyCtrlK)
				f := &w.parallel.form
				if w.menu != "Ask agents" || !f.include || f.context.label != "Selected tasks" || f.context.body != body || w.confirm != nil || len(calls) != 0 {
					t.Fatalf("expected unsent marks in board order, got %q %q %q", w.menu, f.context.label, f.context.body)
				}
			}
			ask()
			if mode == "return" {
				keyboard(w, tcell.KeyEsc)
				screen := composerScreen(t, 110, 30)
				w.paint(screen)
				if w.menu != taskListMenu || w.mods.taskTarget.scope != mod.TasksOpen || w.query.text() != "Review" || w.choice != 1 || len(w.options()) != 2 || !strings.Contains(screenText(screen), "2 marked") {
					t.Fatal("lost marked tasks, filter or selection", screenText(screen))
				}
				ask()
				keyboard(w, tcell.KeyEsc)
			} else {
				const question = "Prioritize these"
				typeText(w, question)
				keyboard(w, tcell.KeyEnter)
				check := func(text string) {
					t.Helper()
					if !strings.Contains(text, question) || !strings.Contains(text, body) {
						t.Error("missing question or selected tasks", text)
					}
					for _, excluded := range []string{"Review UI", "Review archive", request, w.attachment} {
						if strings.Contains(text, excluded) {
							t.Fatal("included unrelated context", excluded)
						}
					}
				}
				if w.confirm == nil || w.approval != sendApproval || len(calls) != 0 {
					t.Fatal("missing host approval", w.notice)
				}
				check(w.question)
				if mode == "changed board" {
					if err := os.WriteFile(saved.Path, []byte(saved.Source+" "), 0600); err != nil {
						t.Fatal(err)
					}
				}
				typeText(w, "y")
				finishSideRequests(t, w)
				if mode == "approve" {
					if len(calls) != 2 {
						t.Fatal("expected both synthetic recipients", len(calls), w.notice)
					}
					check((<-calls).Prompt)
					check((<-calls).Prompt)
				}
			}
			wantDraft := request
			if mode == "approve" {
				wantDraft = ""
			} // Only a successful send consumes the Chat command.
			if len(calls) != 0 || w.draft.text() != wantDraft || w.attachment != "private notes" || w.busy != "" || len(w.history) != 0 {
				t.Fatalf("unexpected dispatch or Chat change %d draft=%q attached=%t busy=%q turns=%d", len(calls), w.draft.text(), w.attachment != "", w.busy, len(w.history))
			}
		})
	}
}
