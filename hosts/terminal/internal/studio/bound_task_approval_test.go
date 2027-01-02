package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBoundTaskApproval(t *testing.T) {
	for _, mode := range []string{"fresh", "unbound", "disabled after review", "disabled before review", "replaced before review"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Desk", []mod.Component{
				{Kind: "navigate", Value: "tasks.active"},
				{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review API", "In progress"}, {"Ship patch", "Done"}, {"Plan tests", "To do"}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
			w.prefs.Agent = "codex"
			w.layout, w.focus = node{Pane: "status"}, 0
			binding := paneBinding{Dashboard: saved.ID, Path: saved.Path}
			w.prefs.Panes = map[string]paneBinding{"status": binding}
			switch mode {
			case "disabled before review":
				w.prefs.Panes["agent"] = paneBinding{Disabled: true}
			case "replaced before review":
				w.prefs.Panes["agent"] = binding
			}
			calls := make(chan agent.Request, 2)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
			w.draft.set("private draft")
			w.attachment = "private notes"
			defer func() {
				if w.draft.text() != "private draft" || w.attachment != "private notes" || len(w.history) != 0 {
					t.Error("comparison changed Chat")
				}
			}()
			w.paint(composerScreen(t, 100, 28))
			keyboard(w, tcell.KeyEnter)
			if rows := w.options(); w.menu != taskListMenu || len(rows) != 1 || rows[0].label != "Review API" {
				t.Fatal("missing scoped list", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyCtrlK)
			if mode == "disabled before review" || mode == "replaced before review" {
				if w.menu != taskListMenu || w.confirm != nil || w.parallel.busy() || len(calls) != 0 {
					t.Fatal("unavailable comparison opened", w.menu, w.notice)
				}
				return
			}
			if w.menu != "Ask agents" || w.confirm != nil || len(calls) != 0 {
				t.Fatal("expected comparison editor", w.menu, w.notice)
			}
			typeText(w, "Prioritize these")
			keyboard(w, tcell.KeyEnter)
			check := func(text string) {
				t.Helper()
				if !strings.Contains(text, "Prioritize these") || !strings.Contains(text, "Task: Review API\nStatus: In progress") || strings.Contains(text, "private") || strings.Contains(text, "Ship patch") || strings.Contains(text, "Plan tests") {
					t.Fatal("unexpected comparison context", text)
				}
			}
			if w.confirm == nil || w.approval != sendApproval || w.parallel.busy() || len(calls) != 0 {
				t.Fatal("expected approval", w.menu, w.notice)
			}
			check(w.question)
			switch mode {
			case "unbound":
				delete(w.prefs.Panes, "status")
			case "disabled after review":
				w.prefs.Panes["agent"] = paneBinding{Disabled: true}
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			if mode != "fresh" {
				if len(calls) != 0 {
					t.Fatal("stale approval dispatched")
				}
				return
			}
			if len(calls) != 1 {
				t.Fatal("expected one approved comparison", w.notice)
			}
			check((<-calls).Prompt)
		})
	}
}
