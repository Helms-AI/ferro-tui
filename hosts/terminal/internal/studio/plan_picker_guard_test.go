package studio

import (
	"context"
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestPlanPickerGuards(t *testing.T) {
	for _, mode := range []string{"changed sibling", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			p := newPointerTest(t, "Chat")
			w := p.workspace
			t.Cleanup(w.parallel.stop)
			t.Cleanup(w.mods.builder.stop)
			w.prefs.ModDirectory = t.TempDir()
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
			calls := make(chan agent.Request, 4)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
				calls <- r
				emit("- [ ] Review " + r.Provider.Name + " changes\n- [ ] Verify results")
				return nil
			}
			w.draft.set("Ask Codex and Claude Code: Plan offline search")
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Ask agents" {
				t.Fatal("expected comparison editor", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || len(calls) != 0 {
				t.Fatal("missing comparison approval", w.notice)
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			p.screen.SetSize(160, 44)
			p.paint(p.screen)
			if len(calls) != 2 || len(w.frame.panes) != 2 || w.active().Pane != "agent" {
				t.Fatal("expected both completed replies", w.notice)
			}
			w.draft.set("private draft")
			w.attachment = "private notes"
			checkLocal := func() {
				t.Helper()
				if w.menu == builderMenu || w.mods.builder.history.Revision() != 0 || w.mods.builder.request.Prompt != "" || len(calls) != 2 || w.confirm != nil || w.busy != "" || w.parallel.busy() || len(w.runs.latest) != 0 || w.draft.text() != "private draft" || w.attachment != "private notes" {
					t.Fatal("unexpected preview, dispatch or lost Chat draft", w.menu, w.notice)
				}
				if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
					t.Fatal("picker wrote or registered a board", err)
				}
			}
			keyboard(w, tcell.KeyCtrlP)
			const command = "Choose tasks from agents"
			typeText(w, command)
			if rows := w.options(); len(rows) != 1 || rows[0].label != command {
				t.Fatal("missing task picker action", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Agent tasks" || len(w.options()) == 0 {
				t.Fatal("missing task picker", w.menu, w.notice)
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Agent tasks" || w.notice == "" {
				t.Fatal("empty selection needs guidance", w.menu, w.notice)
			}
			checkLocal()
			keyboard(w, tcell.KeyCtrlT)
			checkLocal()
			if mode == "changed sibling" {
				sibling := w.layout.leaves()[1-w.focus]
				thread := w.parallel.session(sibling.Agent)
				thread.history[len(thread.history)-1].body = "- [ ] Changed after selection"
				w.notice = ""
				keyboard(w, tcell.KeyEnter)
				if w.notice == "" {
					t.Fatal("missing stale comparison guidance")
				}
			} else {
				keyboard(w, tcell.KeyEscape)
				if w.menu == "Agent tasks" {
					t.Fatal("Escape left picker open")
				}
			}
			checkLocal()
		})
	}
}
