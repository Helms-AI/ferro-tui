package studio

import (
	"context"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestCombinePlansGuards(t *testing.T) {
	for _, mode := range []string{"changed sibling", "separate approvals"} {
		t.Run(mode, func(t *testing.T) {
			p := newPointerTest(t, "Chat")
			w := p.workspace
			t.Cleanup(w.parallel.stop)
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
			calls := make(chan agent.Request, 4)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
				calls <- r
				emit("- [ ] Review " + r.Provider.Name + " changes\n- [ ] Verify results")
				return nil
			}
			approve := func(names string) {
				t.Helper()
				w.draft.set("Ask " + names + ": Plan offline search")
				keyboard(w, tcell.KeyEnter)
				if w.menu != "Ask agents" {
					t.Fatal("missing comparison editor", w.menu, w.notice)
				}
				keyboard(w, tcell.KeyEnter)
				if w.confirm == nil || w.approval != sendApproval {
					t.Fatal("missing comparison approval", w.notice)
				}
				typeText(w, "y")
				finishSideRequests(t, w)
			}
			if mode == "separate approvals" {
				approve("Codex")
				keyboard(w, tcell.KeyF2)
				approve("Claude Code")
				keyboard(w, tcell.KeyF8)
				keyboard(w, tcell.KeyEnter)
			} else {
				approve("Codex and Claude Code")
			}
			p.screen.SetSize(160, 44)
			p.paint(p.screen)
			if len(calls) != 2 || len(w.frame.panes) != 2 || w.active().Pane != "agent" {
				t.Fatal("expected two visible completed checklist replies", w.menu, w.notice)
			}
			for _, id := range []string{"codex", "claude"} {
				history := w.parallel.session(id).history
				if len(history) != 2 || history[0].body != "Plan offline search" || history[1].incomplete {
					t.Fatal("missing completed checklist", id, history)
				}
			}
			w.draft.set("private draft")
			w.attachment = "private notes"
			keyboard(w, tcell.KeyCtrlP)
			const command = "Combine agent checklists"
			typeText(w, command)
			options := w.options()
			if mode == "separate approvals" {
				if len(options) != 0 {
					t.Fatal("same question across unrelated approvals offered combination")
				}
				return
			}
			if len(options) != 1 || options[0].label != command {
				t.Fatal("missing combined checklist action", w.menu, w.notice)
			}
			sibling := w.layout.leaves()[1-w.focus]
			w.parallel.session(sibling.Agent).history[1].body = "- [ ] Changed after selection"
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu == builderMenu || b.history.Revision() != 0 || b.request.Prompt != "" || w.confirm != nil || w.busy != "" || w.parallel.busy() || len(calls) != 2 || len(w.runs.latest) != 0 || w.draft.text() != "private draft" || w.attachment != "private notes" {
				t.Fatal("stale source created a board or dispatched work", w.menu, w.notice)
			}
		})
	}
}
