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

func TestTaskScopeFollowupDoesNotReattachBoard(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Review API", Status: "In progress"}, {Title: "Unrelated", Status: "Done"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	keyboard(w, tcell.KeyF2)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
	w.prefs.Agent = "codex"
	calls := make(chan agent.Request, 2)
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		calls <- r
		emit("Review ready")
		return nil
	}
	w.draft.set("Ask Codex about active tasks on Desk: Summarize")
	w.submit()
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, "Review API") || len(calls) != 0 {
		t.Fatal("expected reviewed task comparison", w.menu, w.notice)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	if len(calls) != 1 || w.active().Pane != "agent" || w.active().Agent != "codex" {
		t.Fatal("expected one completed comparison", w.active().Pane, w.notice)
	}
	first := <-calls
	if !strings.Contains(first.Prompt, "Review API") || strings.Contains(first.Prompt, "Unrelated") {
		t.Fatal("unexpected first task projection")
	}
	changed := strings.Replace(e.Source, "Review API", "Review docs", 1)
	if changed == e.Source {
		t.Fatal("missing task in saved board")
	}
	if err := os.WriteFile(e.Path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	const followup = "What should we do next?"
	typeText(w, followup)
	keyboard(w, tcell.KeyEnter)
	finishSideRequests(t, w)
	if len(calls) != 1 || w.confirm != nil || w.parallel.session("codex").draft.text() != "" {
		t.Fatal("expected a normal follow-up without another task review", w.notice)
	}
	next := <-calls
	if !strings.Contains(next.Prompt, followup) || !strings.Contains(next.Prompt, "Review ready") {
		t.Fatal("missing follow-up or prior answer")
	}
	for _, excluded := range []string{"Attached Active tasks", "Review API", "Review docs", "In progress", "Unrelated", e.Path} {
		if strings.Contains(next.Prompt, excluded) {
			t.Fatal("follow-up reattached task data")
		}
	}
}
