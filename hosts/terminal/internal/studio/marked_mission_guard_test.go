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

func TestMarkedMissionGuards(t *testing.T) {
	for _, filter := range []string{"Review", "unmatched"} {
		t.Run(filter, func(t *testing.T) {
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
			typeText(w, filter)
			if w.menu != taskListMenu || w.mods.taskTarget.marks != 0 || w.query.text() != filter {
				t.Fatal("missing unmarked filtered view", w.menu, w.notice)
			}
			w.notice = ""
			keyboard(w, tcell.KeyCtrlL)
			if filter == "unmatched" {
				if w.menu != taskListMenu || w.query.text() != filter || len(w.options()) != 0 || w.confirm != nil || !saved.Current() {
					t.Fatal("empty search opened a mission or lost its filter", w.menu, w.notice)
				}
			} else {
				const body = "Task: Review API\nStatus: In progress\n\nTask: Review UI\nStatus: To do"
				f := &w.parallel.form
				if w.menu != "Ask agents" || w.query.text() != missionBrief+taskMissionObjective || !f.include || f.context.label != "Selected tasks" || f.context.body != body || w.confirm != nil || len(calls) != 0 {
					t.Fatal("expected unsent mission using only matching open tasks", w.menu, w.notice, f.context)
				}
				keyboard(w, tcell.KeyEnter)
				if w.confirm == nil || w.approval != sendApproval || len(calls) != 0 || !strings.Contains(w.question, body) || !strings.Contains(w.question, taskMissionObjective) {
					t.Fatal("missing mission review", w.question, w.notice)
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
			}
			if len(calls) != 0 || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("unexpected dispatch or Chat change", w.notice)
			}
		})
	}
}
