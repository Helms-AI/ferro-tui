package studio

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowActionGuards(t *testing.T) {
	const action = "Plan a mission from workflow"
	for _, mode := range []string{"edited fields", "rendered again", "unrendered", "comparison disabled"} {
		t.Run(mode, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			t.Cleanup(w.parallel.stop)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil || len(entries) != 1 || !entries[0].Supports("codex") {
				t.Fatal("missing registered workflow", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
			w.prefs.Agent = "codex"
			w.openMod(e.ID)
			if w.active().Pane != "mod" || w.active().Mod != e.ID {
				t.Fatal("expected standalone workflow")
			}
			var calls atomic.Int32
			w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
			f := w.mods.forms[e.ID]
			f.fields["target"].set("Ship offline search")
			if mode != "unrendered" {
				keyboard(w, tcell.KeyEnter)
				if _, err := w.workflowQuestionSource(e.ID); err != nil {
					t.Fatal("expected fresh rendered workflow", err)
				}
			}
			if mode == "comparison disabled" {
				w.prefs.Panes = map[string]paneBinding{"agent": {Disabled: true}}
			}
			keyboard(w, tcell.KeyCtrlP)
			typeText(w, action)
			rows := w.options()
			if w.menu != "Commands" {
				t.Fatal("missing command palette", w.menu)
			}
			if mode == "unrendered" || mode == "comparison disabled" {
				if len(rows) != 0 {
					t.Fatal("unavailable workflow action offered", mode)
				}
			} else {
				if len(rows) != 1 || rows[0].label != action {
					t.Fatal("missing rendered workflow action", w.menu, w.notice)
				}
				f.fields["target"].set("Revised objective")
				if mode == "rendered again" {
					f.refreshTemplate(&e)
					if _, err := w.workflowQuestionSource(e.ID); err != nil {
						t.Fatal("expected fresh replacement result", err)
					}
				}
				before := f.result
				rows[0].choose()
				if w.menu == "Ask agents" || w.parallel.form.source != nil || f.result != before {
					t.Fatal("stale action staged or refreshed workflow", w.menu, w.notice)
				}
			}
			if w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || w.parallel.busy() || calls.Load() != 0 || len(w.history) != 0 || len(w.runs.latest) != 0 || !e.Current() {
				t.Fatal("workflow action changed context or dispatched work", w.notice)
			}
		})
	}
}
