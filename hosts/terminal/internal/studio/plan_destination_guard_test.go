package studio

import (
	"context"
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPlanDestinationGuards(t *testing.T) {
	for _, mode := range []string{"changed sibling", "changed board"} {
		t.Run(mode, func(t *testing.T) {
			board, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Review API", Status: "To do"}})
			if err != nil {
				t.Fatal(err)
			}
			board.Name, board.ID = "Desk", "desk"
			w, e := withMod(t, board, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			t.Cleanup(w.mods.builder.stop)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}})
			w.prefs.Agent = "codex"
			w.layout, w.focus = node{Pane: "chat"}, 0
			calls := make(chan agent.Request, 4)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
				calls <- r
				emit("- [ ] Review " + r.Provider.Name + " changes\n- [ ] Verify results")
				return nil
			}
			w.draft.set("Ask Codex and Claude Code: Plan offline search")
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Ask agents" {
				t.Fatal("missing comparison editor", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || len(calls) != 0 {
				t.Fatal("missing comparison approval", w.notice)
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			w.paint(composerScreen(t, 160, 44))
			if len(calls) != 2 || len(w.frame.panes) != 2 || w.active().Pane != "agent" {
				t.Fatal("expected two completed comparison panes", w.notice)
			}
			w.draft.set("private draft")
			w.attachment = "private notes"
			keyboard(w, tcell.KeyCtrlP)
			typeText(w, "Choose tasks from agents")
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Agent tasks" || len(w.options()) == 0 {
				t.Fatal("missing task picker", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyCtrlT)
			keyboard(w, tcell.KeyTab)
			if rows := w.options(); w.menu != boardChoiceMenu || len(rows) != 1 || rows[0].label != "Desk" || !e.Current() {
				t.Fatal("expected saved board chooser without writing", w.menu, w.notice)
			}
			expected := e.Source
			if mode == "changed sibling" {
				sibling := w.layout.leaves()[1-w.focus]
				thread := w.parallel.session(sibling.Agent)
				thread.history[len(thread.history)-1].body = "- [ ] Changed after marking"
			} else {
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			if w.notice == "" || w.menu == builderMenu || w.mods.builder.history.Revision() != 0 || w.mods.builder.request.Prompt != "" || len(calls) != 2 || w.confirm != nil || w.busy != "" || w.parallel.busy() || len(w.runs.latest) != 0 {
				t.Fatal("expected safe rejection without preview or dispatch", w.menu, w.notice)
			}
			if w.draft.text() != "private draft" || w.attachment != "private notes" || string(mustRead(t, e.Path)) != expected {
				t.Fatal("changed board or private Chat state")
			}
		})
	}
}
