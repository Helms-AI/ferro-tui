package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowMissionGuards(t *testing.T) {
	const request = "Plan a mission using workflow Daily"
	for _, mode := range []string{"missing", "unrendered", "stale staging", "stale preview", "stale approval"} {
		t.Run(mode, func(t *testing.T) {
			form, err := mod.TextWorkflow("Daily", []string{"Objective", "Constraints"})
			if err != nil {
				t.Fatal(err)
			}
			form.ID, form.Name = "daily", "Daily"
			if mode == "missing" {
				form.ID, form.Name, form.Title = "other", "Other", "Other"
			}
			w, e := withMod(t, form, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil || len(entries) != 1 || !entries[0].Supports("codex") {
				t.Fatal("expected workflow binding", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
			w.prefs.Agent = "codex"
			w.openMod(e.ID)
			const objective = "Ship offline search"
			typeText(w, objective)
			if mode != "unrendered" {
				keyboard(w, tcell.KeyEnter)
				if !strings.Contains(w.mods.forms[e.ID].result, objective) {
					t.Fatal("missing rendered objective", w.notice)
				}
			}
			keyboard(w, tcell.KeyF2)
			calls := make(chan agent.Request, 2)
			w.parallel.stream = func(_ context.Context, r agent.Request, _ func(string)) error { calls <- r; return nil }
			w.draft.set(request)
			w.attachment = "private notes"
			change := func() { w.mods.forms[e.ID].fields["objective"].set("Changed after rendering") }
			checkLocal := func() {
				t.Helper()
				if w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || w.parallel.busy() || len(calls) != 0 || len(w.history) != 0 || len(w.runs.latest) != 0 || !e.Current() {
					t.Fatal("mission changed Chat or dispatched work", w.notice)
				}
			}
			if mode == "stale staging" {
				change()
			}
			if !w.localDashboardRequest(request) {
				t.Fatal("workflow mission would escape local routing")
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			checkLocal()
			if w.confirm != nil {
				t.Fatal("bypassed question editor")
			}
			switch mode {
			case "missing", "unrendered", "stale staging":
				if w.menu != "" || w.notice == "" {
					t.Fatal("expected safe correction before staging", w.menu, w.notice)
				}
				return
			}
			if w.menu != "Ask agents" || !w.parallel.form.include || !strings.Contains(w.parallel.form.context.body, objective) {
				t.Fatal("expected a reviewed workflow snapshot", w.menu, w.notice)
			}
			if mode == "stale preview" {
				change()
			}
			keyboard(w, tcell.KeyEnter)
			checkLocal()
			if mode == "stale preview" {
				if w.confirm != nil {
					t.Fatal("stale form reached approval")
				}
				return
			}
			if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, objective) || strings.Contains(w.question, w.attachment) {
				t.Fatal("missing isolated approval", w.notice)
			}
			change()
			typeText(w, "y")
			finishSideRequests(t, w)
			checkLocal()
		})
	}
}
