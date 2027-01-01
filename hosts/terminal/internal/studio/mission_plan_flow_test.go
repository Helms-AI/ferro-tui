package studio

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestMissionPlanFromChatToBoard(t *testing.T) {
	w := newPointerTest(t, "Chat").workspace
	t.Cleanup(w.parallel.stop)
	t.Cleanup(w.mods.builder.stop)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}, {ID: "ollama", Name: "Ollama"}}
	w.attachmentName, w.attachment = "Private note", "private context"
	w.history = []turn{{who: "You", body: "private history"}}
	calls := make(chan agent.Request, 4)
	tasks := map[string]string{"codex": "Build local index", "claude": "Design cache invalidation"}
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		calls <- r
		emit("- [ ] " + tasks[r.Provider.ID] + "\n- [ ] Verify offline results")
		return nil
	}
	const objective = "Ship offline search"
	const request = "Plan a mission with Codex and Claude Code: " + objective
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Ask agents" || !w.localDashboardRequest(request) || w.confirm != nil || len(calls) != 0 || w.draft.text() != request {
		t.Fatal("expected unsent local mission editor", w.menu, w.notice)
	}
	f := w.parallel.form
	prompt := w.query.text()
	if f.include || !f.selected["codex"] || !f.selected["claude"] || f.selected["ollama"] || !strings.Contains(prompt, objective) || !strings.Contains(prompt, "- [ ]") || strings.Contains(prompt, "private") {
		t.Fatal("expected only selected recipients and editable checklist instructions")
	}
	const edit = "Include test coverage."
	typeText(w, " "+edit)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, edit) || !strings.Contains(w.question, objective) || strings.Contains(w.question, "private") || len(calls) != 0 {
		t.Fatal("mission must show edited plan for review before dispatch", w.notice)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	if len(calls) != 2 || w.active().Pane != "agent" {
		t.Fatal("expected two completed side requests", len(calls), w.notice)
	}
	seen := make(map[string]bool)
	for len(calls) > 0 {
		r := <-calls
		if seen[r.Provider.ID] || tasks[r.Provider.ID] == "" || strings.Contains(r.Prompt, "private") || !strings.Contains(r.Prompt, edit) || !strings.Contains(r.Prompt, objective) || !strings.Contains(r.Prompt, "- [ ]") {
			t.Fatal("unexpected mission recipient or content", r.Provider.ID)
		}
		seen[r.Provider.ID] = true
	}
	selected := w.active().Agent
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Create board from checklist")
	if len(w.options()) != 1 {
		t.Fatal("missing checklist action", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	rows, err := b.preview.entry.Manifest.DashboardTasks()
	if w.menu != builderMenu || b.history.Revision() != 1 || err != nil || len(rows) != 2 || rows[0].Title != tasks[selected] || rows[1].Title != "Verify offline results" || rows[0].Status != "To do" || rows[1].Status != "To do" {
		t.Fatal("expected local board from just the focused checklist", w.menu, w.notice, err)
	}
	raw, err := json.Marshal(b.preview.entry.Manifest)
	if err != nil || strings.Contains(string(raw), "private") || w.attachment != "private context" || len(w.history) != 1 || w.history[0].body != "private history" || w.confirm != nil || w.busy != "" || len(calls) != 0 || w.parallel.busy() || b.request.Prompt != "" || len(w.runs.latest) != 0 {
		t.Fatal("board preview leaked context or dispatched extra work", w.notice)
	}
}
