package studio

import (
	"context"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewOriginWithoutContext(t *testing.T) {
	for _, stage := range []string{"preview", "approval"} {
		t.Run(stage, func(t *testing.T) {
			m, err := mod.PromptWorkflow("Release")
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name, m.ReviewQuestion = "daily", "Daily", "Which blockers remain?"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
			w.prefs.Agent = "codex"
			var calls atomic.Int32
			w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
			typeText(w, "private objective")
			keyboard(w, tcell.KeyEnter)
			if !strings.Contains(w.mods.forms[saved.ID].result, "private objective") {
				t.Fatal("missing rendered brief", w.notice)
			}
			keyboard(w, tcell.KeyF2)
			const request = "Review workflow Daily with Codex"
			w.draft.set(request)
			w.attachment = "private attachment"
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Ask agents" || !w.parallel.form.include || w.query.text() != m.ReviewQuestion {
				t.Fatal("missing review editor", w.menu, w.notice)
			}
			const edit = " Include rollback."
			typeText(w, edit)
			keyboard(w, tcell.KeyBacktab)
			typeText(w, " ")
			if w.parallel.form.include || w.query.text() != m.ReviewQuestion+edit {
				t.Fatal("expected edited question without brief")
			}
			if stage == "approval" {
				keyboard(w, tcell.KeyEnter)
				if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, m.ReviewQuestion+edit) || strings.Contains(w.question, "private") {
					t.Fatal("approval must show edited question without private context", w.notice)
				}
			}
			changed := strings.Replace(saved.Source, m.ReviewQuestion, "Which tests remain?", 1)
			if changed == saved.Source {
				t.Fatal("fixture missing review question")
			}
			if err := os.WriteFile(saved.Path, []byte(changed), 0600); err != nil {
				t.Fatal(err)
			}
			w.notice = ""
			if stage == "preview" {
				keyboard(w, tcell.KeyEnter)
			} else {
				typeText(w, "y")
				finishSideRequests(t, w)
			}
			if calls.Load() != 0 || w.confirm != nil || w.notice == "" {
				t.Fatalf("stale preset reached %s: calls=%d confirmation=%v notice=%q", stage, calls.Load(), w.confirm != nil, w.notice)
			}
			if w.draft.text() != request || w.attachment != "private attachment" || w.busy != "" || w.parallel.busy() || string(mustRead(t, saved.Path)) != changed {
				t.Fatal("changed Chat, dispatched work or overwrote source", w.notice)
			}
		})
	}
}
