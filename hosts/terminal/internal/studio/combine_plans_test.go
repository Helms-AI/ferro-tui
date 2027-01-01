package studio

import (
	"context"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestCombinedPlansRejectConflictingStatus(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		if r.Provider.ID == "claude" {
			emit("- [x] Verify cache")
		} else {
			emit("- [ ] Verify cache")
		}
		return nil
	}
	w.draft.set("Plan a mission: Ship search")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	p.screen.SetSize(160, 46)
	w.paint(p.screen)
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Combine agent checklists")
	if len(w.options()) != 1 {
		t.Fatal("expected local combine command")
	}
	w.paint(p.screen)
	keyboard(w, tcell.KeyEnter)
	if w.mods.builder.history.Revision() != 0 || w.notice == "" || strings.Contains(w.notice, "Verify cache") {
		t.Fatal("conflicting tasks must not be silently reconciled", w.notice)
	}
}

func TestCombinedPlansExcludeSeparateRetry(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		if r.Provider.ID == "codex" {
			return context.Canceled
		}
		emit("- [ ] Verify cache")
		return nil
	}
	w.draft.set("Ask agents: Plan a cache")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	w.focus = 0
	if w.active().Agent != "codex" || w.parallel.session("codex").failed == nil {
		t.Fatal("expected interrupted first reply")
	}
	w.retrySide()
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		emit("- [ ] New objective")
		return nil
	}
	w.parallel.session("codex").draft.set("Different objective")
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil {
		typeText(w, "y")
	}
	finishSideRequests(t, w)
	p.screen.SetSize(160, 46)
	w.paint(p.screen)
	if _, ok := w.selectedAgentReply(); !ok {
		t.Fatal("expected completed retry", w.notice)
	}
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Combine agent checklists")
	if len(w.options()) != 0 {
		t.Fatal("separately reviewed retry cannot be combined with the original comparison")
	}
}
