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

func TestOutlineEditGuard(t *testing.T) {
	for _, scenario := range []string{"stage", "stale file", "switched provider", "duplicate action", "existing builder", "changed digest"} {
		t.Run(scenario, func(t *testing.T) {
			button := mod.Component{Kind: "button", Action: "test"}
			view := []mod.Component{{Kind: "metric", Binding: "run.test"}, button}
			if scenario == "duplicate action" {
				view = append(view, mod.Component{Kind: "group", Children: []mod.Component{button}})
			}
			m, err := mod.Dashboard("Quality", view)
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "quality", "Quality"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.agents = []agent.Provider{{ID: "codex"}, {ID: "claude"}}
			w.prefs.Agent = "codex"
			e.Bindings = []mod.Binding{{Provider: "codex"}, {Provider: "claude"}}
			w.mods.entries[0] = e
			var calls atomic.Int32
			w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
			w.draft.set("unsent notes")
			w.attachment = "private attachment"
			if scenario == "existing builder" {
				if !w.reviseMod(e) {
					t.Fatal(w.notice)
				}
				w.mods.builder.instruction.set("unsent design")
			}
			w.inspectDashboard(e)
			s := composerScreen(t, 80, 24)
			w.paint(s)
			keyboard(w, tcell.KeyDown)
			w.paint(s)
			if w.menu != dashboardInspector || w.mods.inspection.selected != 1 {
				t.Fatal("could not select button", screenText(s))
			}
			switch scenario {
			case "stale file":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "switched provider":
				w.prefs.Agent = "claude"
			case "changed digest":
				w.mods.entries[0].Digest = "changed"
			}
			before, err := os.ReadFile(e.Path)
			if err != nil {
				t.Fatal(err)
			}
			typeText(w, "/")
			b := &w.mods.builder
			if scenario == "stage" {
				id, remove, matched, parseErr := requestedButtonEdit(b.instruction.text())
				if w.menu != builderMenu || !matched || !remove || parseErr != nil || id != "test" || b.original == nil || b.original.Path != e.Path || b.history.Revision() != 1 || len(b.preview.entry.View) != 2 || b.stage != builderChat || len(b.turns) != 0 {
					t.Fatalf("expected editable test button removal without applying it: %s %q %s", w.menu, b.instruction.text(), w.notice)
				}
				prior := b.instruction.text()
				typeText(w, "!")
				if b.instruction.text() != prior+"!" {
					t.Fatal("instruction not focused", b.instruction.text())
				}
			} else {
				if w.menu == builderMenu {
					t.Fatal("opened builder from invalid selection")
				}
				if scenario == "existing builder" {
					if b.instruction.text() != "unsent design" || b.history.Revision() != 1 {
						t.Fatal("overwrote builder")
					}
				} else if b.instruction.text() != "" || b.history.Revision() != 0 || b.original != nil {
					t.Fatal("staged unsafe edit")
				}
			}
			if w.draft.text() != "unsent notes" || w.attachment != "private attachment" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.cancel != nil || b.request.Prompt != "" || calls.Load() != 0 {
				t.Fatal("changed Chat or dispatched work")
			}
			if after, err := os.ReadFile(e.Path); err != nil || string(before) != string(after) {
				t.Fatal("changed saved dashboard", err)
			}
		})
	}
}
