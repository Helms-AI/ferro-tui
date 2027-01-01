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

func TestTaskMissionFlow(t *testing.T) {
	for _, mode := range []string{"approved", "stale"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{
				{Title: "Review API", Status: "In progress"},
				{Title: "private archived work", Status: "Done"},
				{Title: "Confirm fix", Status: "To do"},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			keyboard(w, tcell.KeyF2)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude", "ollama"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}, {ID: "ollama", Name: "Ollama"}}})
			w.prefs.Agent = "codex"
			w.attachment = "private notes"
			w.history = []turn{{who: "You", body: "private history"}}
			calls := make(chan agent.Request, 4)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
				calls <- r
				emit("- [ ] Verify changes")
				return nil
			}
			const objective = "Prioritize verification"
			const request = "Plan a mission with Codex and Claude Code from open tasks on Desk: " + objective
			const body = "Task: Review API\nStatus: In progress\n\nTask: Confirm fix\nStatus: To do"
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			f := w.parallel.form
			if w.menu != "Ask agents" || !w.localDashboardRequest(request) || w.confirm != nil || len(calls) != 0 || w.draft.text() != request {
				t.Fatal("expected an unsent mission editor", w.menu, w.notice)
			}
			if !f.selected["codex"] || !f.selected["claude"] || f.selected["ollama"] || !f.include || f.context.body != body || w.query.text() != missionBrief+objective {
				t.Fatal("expected only requested agents and separate open task context", f.context.body)
			}
			const edit = " Include a rollback check."
			typeText(w, edit)
			edited := missionBrief + objective + edit
			if w.query.text() != edited {
				t.Fatal("mission prompt was not editable")
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || len(calls) != 0 || !strings.Contains(w.question, edited) || !strings.Contains(w.question, body) || strings.Contains(w.question, "private") {
				t.Fatal("expected approved content review before any dispatch", w.notice)
			}
			if mode == "stale" {
				if err := os.WriteFile(saved.Path, []byte(saved.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			if w.attachment != "private notes" || len(w.history) != 1 || w.history[0].body != "private history" {
				t.Fatal("unrelated Chat changed")
			}
			if mode == "stale" {
				if len(calls) != 0 || w.parallel.busy() || w.draft.text() != request || w.notice == "" {
					t.Fatal("stale mission dispatched or lost original request", w.notice)
				}
				return
			}
			if len(calls) != 2 || !saved.Current() {
				t.Fatal("expected two approved requests and unchanged board", len(calls), w.notice)
			}
			want := (sideRequest{text: edited, comparisonSnapshot: comparisonSnapshot{context: f.context}, isolated: true}).prompt(nil)
			pending := map[string]bool{"codex": true, "claude": true}
			for len(calls) > 0 {
				r := <-calls
				if !pending[r.Provider.ID] || r.Prompt != want || strings.Contains(r.Prompt, "private") {
					t.Fatal("incorrect recipient or unreviewed mission content", r.Provider.ID)
				}
				delete(pending, r.Provider.ID)
			}
		})
	}
}
