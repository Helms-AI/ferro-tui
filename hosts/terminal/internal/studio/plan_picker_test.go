package studio

import (
	"context"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestChoosePlanStatus(t *testing.T) {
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
	rows := w.options()
	if len(rows) != 2 || !strings.Contains(rows[0].detail, "Codex") || !strings.Contains(rows[1].detail, "Claude Code") {
		t.Fatal("missing alternative statuses and sources")
	}
	keyboard(w, tcell.KeyCtrlT)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyCtrlT)
	if w.notice == "" {
		t.Fatal("no conflict guidance")
	}
	keyboard(w, tcell.KeyEnter)
	tasks, err := w.mods.builder.preview.entry.Manifest.DashboardTasks()
	if err != nil || len(tasks) != 1 || tasks[0].Status != "To do" {
		t.Fatal("conflict changed prior selection", err)
	}
}
