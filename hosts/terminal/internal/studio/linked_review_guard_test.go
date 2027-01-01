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

func TestLinkedReviewGuards(t *testing.T) {
	for _, stage := range []string{"palette", "approval"} {
		for _, change := range []string{"redirect dashboard", "change workflow"} {
			t.Run(stage+"/"+change, func(t *testing.T) {
				board, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:daily"}})
				if err != nil {
					t.Fatal(err)
				}
				board.ID, board.Name = "desk", "Desk"
				w, _ := withMod(t, board, nil)
				t.Cleanup(w.mods.stop)
				t.Cleanup(w.parallel.stop)
				for _, id := range []string{"daily", "other"} {
					form, err := mod.PromptWorkflow("Release")
					if err != nil {
						t.Fatal(err)
					}
					form.ID, form.Name, form.ReviewQuestion = id, id, "Review "+id+"?"
					if err := w.modCatalog().Create(t.TempDir(), form); err != nil {
						t.Fatal(err)
					}
				}
				entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
				if err != nil || len(entries) != 3 {
					t.Fatal("missing registrations", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
				w.prefs.Agent = "codex"
				var calls atomic.Int32
				w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
				for _, id := range []string{"daily", "other"} {
					w.openMod(id)
					typeText(w, id+" objective")
					keyboard(w, tcell.KeyEnter)
					if brief, err := w.workflowQuestionSource(id); err != nil || !strings.Contains(brief.body, id+" objective") {
						t.Fatal("missing rendered brief", id, err, w.notice)
					}
				}
				w.openMod(board.ID)
				w.draft.set("private draft")
				w.attachment = "private notes"
				w.paint(composerScreen(t, 120, 36))
				if w.active().Mod != board.ID {
					t.Fatal("dashboard not focused")
				}
				keyboard(w, tcell.KeyCtrlP)
				const action = "Review linked workflow"
				typeText(w, action)
				rows := w.options()
				if w.menu != "Commands" || len(rows) != 1 || rows[0].label != action {
					t.Fatal("missing linked review action", w.menu, w.notice)
				}
				if stage == "approval" {
					keyboard(w, tcell.KeyEnter)
					if w.menu != "Ask agents" || w.query.text() != "Review daily?" || !strings.Contains(w.parallel.form.context.body, "daily objective") {
						t.Fatal("wrong linked workflow", w.menu, w.notice)
					}
					keyboard(w, tcell.KeyEnter)
					if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, "daily objective") || strings.Contains(w.question, "other objective") || strings.Contains(w.question, "private") {
						t.Fatal("expected isolated review", w.notice)
					}
				}
				target := w.modNamed("daily")
				changed := strings.Replace(target.Source, "Review daily?", "Changed question?", 1)
				if change == "redirect dashboard" {
					target = w.modNamed("desk")
					changed = strings.Replace(target.Source, "workflow:daily", "workflow:other", 1)
				}
				if changed == target.Source {
					t.Fatal("fixture did not change source")
				}
				if err := os.WriteFile(target.Path, []byte(changed), 0600); err != nil {
					t.Fatal(err)
				}
				w.notice = ""
				if stage == "palette" {
					rows[0].choose()
					if w.menu == "Ask agents" || w.parallel.form.source != nil {
						t.Fatal("stale action staged a review", w.menu, w.notice)
					}
				} else {
					typeText(w, "y")
					finishSideRequests(t, w)
				}
				if calls.Load() != 0 || w.notice == "" || w.active().Mod != board.ID || w.draft.text() != "private draft" || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || w.parallel.busy() || len(w.history) != 0 || len(w.runs.latest) != 0 || string(mustRead(t, target.Path)) != changed {
					t.Fatal("stale action switched target, dispatched or changed context", calls.Load(), w.menu, w.notice)
				}
			})
		}
	}
}
