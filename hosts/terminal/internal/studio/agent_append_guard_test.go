package studio

import (
	"context"
	"os"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestAgentAppendGuard(t *testing.T) {
	for _, mode := range []string{"changed reply", "different pane", "changed board"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Checkout", []mod.TaskSnapshot{{Title: "Review API", Status: "In progress"}})
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Checkout", "checkout"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			w.layout = node{Split: "row", Ratio: 50, A: &node{Pane: "agent", Agent: "codex"}, B: &node{Pane: "agent", Agent: "claude"}}
			w.focus = 0
			w.prefs.Agent = "offline"
			w.draft.set("private Chat draft")
			w.attachment = "private notes"
			var calls atomic.Int32
			w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
			for _, pane := range w.layout.leaves() {
				thread := w.parallel.session(pane.Agent)
				thread.history = []turn{{who: "You", body: "What next?"}, {who: agentLabel(pane.Agent), body: "- [ ] Test retries", report: &requestReport{side: true, state: requestComplete, details: agent.Details{ProviderID: pane.Agent}}}}
			}
			keyboard(w, tcell.KeyCtrlP)
			const command = "Add checklist to board"
			typeText(w, command)
			if rows := w.options(); len(rows) != 1 || rows[0].label != command {
				t.Fatal("missing agent checklist append command", w.menu)
			}
			keyboard(w, tcell.KeyEnter)
			rows := w.options()
			if w.menu == "" || w.menu == "Commands" || len(rows) != 1 || rows[0].label != "Checkout" {
				t.Fatal("expected saved board picker", w.menu, w.notice)
			}
			switch mode {
			case "changed reply":
				w.parallel.threads["codex"].history[1].body = "- [ ] New task"
			case "different pane":
				w.focus = 1
			case "changed board":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			before := string(mustRead(t, e.Path))
			rows[0].choose()
			b := &w.mods.builder
			if w.menu == builderMenu || b.history.Revision() != 0 || b.request.Prompt != "" || w.confirm != nil || w.busy != "" || calls.Load() != 0 || w.parallel.busy() {
				t.Fatal("stale choice opened preview or dispatched", w.menu, w.notice)
			}
			if w.draft.text() != "private Chat draft" || w.attachment != "private notes" || string(mustRead(t, e.Path)) != before {
				t.Fatal("changed Chat or board")
			}
		})
	}
}
