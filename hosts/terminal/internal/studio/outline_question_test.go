package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewOutlineQuestion(t *testing.T) {
	m, err := mod.Dashboard("private title", []mod.Component{{Kind: "text", Value: "private note"}, {Kind: "button", Label: "private alias", Action: "test"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "private-board", "private board"
	w, _ := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	keyboard(w, tcell.KeyF2)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.prefs.Agent = "codex"
	w.attachment = "private attachment"
	w.draft.set("private draft")
	calls := make(chan agent.Request, 3)
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
	w.inspectDashboard(entries[0])
	keyboard(w, tcell.KeyEnd)
	typeText(w, "a")
	if w.menu != "Ask agents" || w.confirm != nil || w.query.text() == "" {
		t.Fatal("missing component review", w.menu, w.notice)
	}
	screen := composerScreen(t, 100, 30)
	w.paint(screen)
	if !strings.Contains(screenText(screen), w.query.text()) {
		t.Fatal("component question wraps in a standard editor")
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || len(calls) != 0 || strings.Contains(w.question, "private") || !strings.Contains(w.question, "Run tests") {
		t.Fatal(w.question, w.notice)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	if len(calls) != 2 || w.attachment != "private attachment" || w.draft.text() != "private draft" {
		t.Fatal("draft, attachment or recipient mismatch")
	}
	for range 2 {
		r := <-calls
		if strings.Contains(r.Prompt, "private") || !strings.Contains(r.Prompt, "Run tests") {
			t.Fatal("unexpected projection")
		}
	}
}
