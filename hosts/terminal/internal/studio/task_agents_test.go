package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewSelectedTaskWithAgents(t *testing.T) {
	const title = "Review on staging: \"API\" @private"
	m, err := mod.Dashboard("Release", []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"unrelated", "Done"}, {title, "To do"}}}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Release", "release"
	w, _ := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	keyboard(w, tcell.KeyF2)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.prefs.Agent = "codex"
	w.attachment = "unrelated notes"
	calls := make(chan agent.Request, 3)
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
	defer w.parallel.stop()
	w.draft.set("Show tasks on Release")
	w.submit()
	typeText(w, "staging")
	keyboard(w, tcell.KeyEnter)
	if w.menu != taskActionsMenu {
		t.Fatal(w.menu, w.notice)
	}
	for i, row := range w.options() {
		if row.label == "Ask agents" {
			w.choice = i
			keyboard(w, tcell.KeyEnter)
			break
		}
	}
	if w.menu != "Ask agents" || w.query.text() != "" || w.confirm != nil || len(calls) != 0 {
		t.Fatal("expected a blank comparison editor", w.menu, w.notice)
	}
	typeText(w, "What should we test?")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, title) || !strings.Contains(w.question, "Status: To do") || strings.Contains(w.question, "unrelated") || len(calls) != 0 {
		t.Fatal(w.question, w.notice)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	if len(calls) != 2 || w.attachment != "unrelated notes" || w.draft.text() != "" {
		t.Fatal("wrong recipient count or state")
	}
	for range 2 {
		r := <-calls
		if !strings.Contains(r.Prompt, title) || strings.Contains(r.Prompt, "unrelated") {
			t.Fatal("incorrect task context")
		}
	}
}
