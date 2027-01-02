package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestAskReviewGuards(t *testing.T) {
	const request = "Review workflow Daily"
	for _, tc := range []struct{ name, cmd string }{
		{"missing preset", request},
		{"missing preset named", request + " with Codex"},
		{"stale brief", request},
		{"stale named brief", request + " with Codex"},
		{"absent recipient", request + " with Claude Code"},
		{"missing name", "Review workflow"},
		{"invalid name", "Review workflow ../Daily"},
		{"unknown workflow", "Review workflow Missing with Codex"},
		{"missing selector", request + " with"},
		{"partial selector", request + " with Codex and"},
		{"chained selector", request + " with Codex then publish"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := mod.PromptWorkflow("Daily")
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "daily", "Daily"
			if !strings.HasPrefix(tc.name, "missing preset") {
				m.ReviewQuestion = "Which blockers remain?"
			}
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil || len(entries) != 1 || !entries[0].Supports("codex") {
				t.Fatal("expected Codex binding", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
			w.prefs.Agent = "codex"
			w.openMod(e.ID)
			typeText(w, "private objective")
			keyboard(w, tcell.KeyEnter)
			if _, err := w.workflowQuestionSource(e.ID); err != nil {
				t.Fatal(err)
			}
			keyboard(w, tcell.KeyF2)
			if strings.HasPrefix(tc.name, "stale") {
				w.mods.forms[e.ID].fields["target"].set("private update")
			}
			calls := make(chan agent.Request, 2)
			w.parallel.stream = func(_ context.Context, r agent.Request, _ func(string)) error { calls <- r; return nil }
			w.draft.set(tc.cmd)
			w.attachment = "private notes"
			if !w.localDashboardRequest(tc.cmd) {
				t.Fatal("workflow review would escape local routing")
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			if w.menu != "" || w.notice == "" || strings.Contains(w.notice, "private") || w.confirm != nil || w.parallel.form.source != nil {
				t.Fatal("expected local correction before review", w.menu, w.notice)
			}
			if w.draft.text() != tc.cmd || w.attachment != "private notes" || w.busy != "" || w.parallel.busy() || len(calls) != 0 || len(w.history) != 0 || len(w.runs.latest) != 0 || !e.Current() {
				t.Fatal("rejected review changed Chat or dispatched work", w.notice)
			}
		})
	}
}
