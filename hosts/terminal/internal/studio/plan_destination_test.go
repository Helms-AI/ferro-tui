package studio

import (
	"context"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"

	"testing"
)

func TestPlanDestinationUnavailable(t *testing.T) {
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
	typeText(w, "Choose tasks from agents")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyTab)
	if w.menu != planPickerMenu || w.notice == "" {
		t.Fatal("no selection needs guidance")
	}
	keyboard(w, tcell.KeyCtrlT)
	keyboard(w, tcell.KeyTab)
	if w.menu != planPickerMenu || w.notice == "" {
		t.Fatal("no destinations should keep picker open")
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu {
		t.Fatal("could not fall back to new board", w.notice)
	}
}
