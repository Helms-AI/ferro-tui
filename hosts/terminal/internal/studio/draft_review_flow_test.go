package studio

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDraftReviewFlow(t *testing.T) {
	for _, mode := range []string{"approved", "changed answer"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			t.Cleanup(w.parallel.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			origin := w.active()
			w.attachment = "private attachment"
			w.history = []turn{{who: "You", body: "private history"}}
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
			w.prefs.Agent = "codex"
			calls := make(chan agent.Request, 4)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
				calls <- r
				emit("Fixture review " + r.Provider.ID)
				return nil
			}
			m, err := mod.PromptWorkflow("Check release readiness")
			if err != nil {
				t.Fatal(err)
			}
			m.ReviewQuestion = "Which checks remain?"
			if !w.previewFormTemplate(m) {
				t.Fatal("expected preview")
			}
			b := &w.mods.builder
			typeText(w, "Ship offline search")
			s := composerScreen(t, 150, 48)
			w.paint(s)
			if !strings.Contains(b.preview.form.result, "‹Notes›") {
				t.Fatal("expected blank field cue in local preview")
			}
			const body = "Check release readiness\n\nTarget: Ship offline search\nNotes: "
			check := func() {
				t.Helper()
				if w.active() != origin || w.active().Pane != "chat" || len(w.layout.leaves()) != 1 || w.draft.text() != "private draft" || w.attachment != "private attachment" || len(w.history) != 1 || w.history[0].body != "private history" {
					t.Fatal("changed unrelated Chat or layout", w.menu, w.notice)
				}
				if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 || b.original != nil || b.history.Revision() != 1 {
					t.Fatal("saved or changed draft", err)
				}
			}
			open := func() {
				t.Helper()
				keyboard(w, tcell.KeyCtrlK)
				f := w.parallel.form
				if w.menu != "Ask agents" || w.confirm != nil || !f.include || f.context.body != body || !f.selected["codex"] || !f.selected["claude"] || w.query.text() != m.ReviewQuestion || len(calls) != 0 {
					t.Fatal("expected editable review and exact draft brief without cues", w.menu, w.notice)
				}
				check()
			}
			open()
			keyboard(w, tcell.KeyEscape)
			if w.menu != builderMenu || b.preview.form.values()["target"] != "Ship offline search" || len(calls) != 0 {
				t.Fatal("cancel lost form or dispatched work", w.menu, w.notice)
			}
			check()
			open()
			const edit = " Include rollback checks."
			typeText(w, edit)
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || len(calls) != 0 || !strings.Contains(w.question, m.ReviewQuestion+edit) || !strings.Contains(w.question, body) || strings.Contains(w.question, "private") || strings.Contains(w.question, "‹Notes›") {
				t.Fatal("missing isolated approval", w.menu, w.notice)
			}
			approval := w.question
			if mode == "changed answer" {
				b.preview.form.fields["target"].set("Different target")
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			check()
			if mode == "changed answer" {
				if len(calls) != 0 || w.confirm != nil || w.notice == "" || b.preview.form.values()["target"] != "Different target" {
					t.Fatal("stale approval dispatched or lost updated draft", w.notice)
				}
				return
			}
			if w.menu != builderMenu || len(calls) != 2 {
				t.Fatal("expected both fake reviews in builder", w.menu, w.notice, len(calls))
			}
			seen := map[string]bool{}
			for range 2 {
				r := <-calls
				seen[r.Provider.ID] = true
				if !strings.Contains(approval, r.Prompt) || !strings.Contains(r.Prompt, body) || !strings.Contains(r.Prompt, m.ReviewQuestion+edit) || strings.Contains(r.Prompt, "private") || strings.Contains(r.Prompt, "‹Notes›") {
					t.Fatal("sent unreviewed content")
				}
			}
			w.paint(s)
			if !seen["codex"] || !seen["claude"] || !strings.Contains(screenText(s), "Fixture review") {
				t.Fatal("missing draft review results")
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != builderMenu || b.stage != builderChat || b.preview.form.values()["target"] != "Ship offline search" {
				t.Fatal("expected editable draft after results", w.menu, w.notice)
			}
			if !b.focus {
				keyboard(w, tcell.KeyTab)
			}
			typeText(w, " now")
			if b.preview.form.values()["target"] != "Ship offline search now" {
				t.Fatal("draft no longer editable")
			}
			check()
		})
	}
}
