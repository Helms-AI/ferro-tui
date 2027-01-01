package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowComparisonFromChat(t *testing.T) {
	for _, mode := range []string{"send", "unrendered", "stale preview", "stale approval", "omit"} {
		t.Run(mode, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
			w.prefs.Agent = "codex"
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.openMod(e.ID)
			typeText(w, "@missing.ferro")
			if mode != "unrendered" {
				keyboard(w, tcell.KeyEnter)
				if !strings.Contains(w.mods.forms[e.ID].result, "@missing.ferro") {
					t.Fatal(w.notice)
				}
			}
			keyboard(w, tcell.KeyF2)
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
			w.prefs.Agent = "codex"
			if w.active().Pane != "chat" {
				t.Fatal(w.active().Pane)
			}
			calls := make(chan agent.Request, 2)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
				calls <- r
				emit("review")
				return nil
			}
			defer w.parallel.stop()
			const draft = "Ask Codex using workflow Weekly Review: What is missing?"
			w.draft.set(draft)
			w.submit()
			if !w.localDashboardRequest(draft) || len(calls) != 0 || w.confirm != nil || w.draft.text() != draft {
				t.Fatal("bypassed staging")
			}
			if mode == "unrendered" {
				if w.menu != "" || w.notice == "" {
					t.Fatal(w.menu, w.notice)
				}
				return
			}
			if w.menu != "Ask agents" || w.query.text() != "What is missing?" || !w.parallel.form.include {
				t.Fatal("missing workflow", w.notice)
			}
			change := func() { w.mods.forms[e.ID].fields["target"].set("updated") }
			if mode == "stale preview" {
				change()
			}
			if mode == "omit" {
				keyboard(w, tcell.KeyBacktab)
				typeText(w, " ")
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "stale preview" {
				if w.confirm != nil || len(calls) != 0 {
					t.Fatal("stale preview")
				}
				return
			}
			if w.confirm == nil || w.approval != sendApproval || strings.Contains(w.question, "private notes") || strings.Contains(w.question, "@missing.ferro") != (mode != "omit") || len(calls) != 0 {
				t.Fatal(w.question, w.notice)
			}
			if mode == "stale approval" {
				change()
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			if mode == "stale approval" {
				if len(calls) != 0 || w.draft.text() != draft {
					t.Fatal("stale send")
				}
				return
			}
			if len(calls) != 1 || w.attachment != "private notes" {
				t.Fatal("lost attachment or request", w.notice)
			}
			r := <-calls
			if strings.Contains(r.Prompt, "private notes") || strings.Contains(r.Prompt, "@missing.ferro") != (mode != "omit") {
				t.Fatal("wrong context")
			}
		})
	}
}
