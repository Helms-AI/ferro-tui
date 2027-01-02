package studio

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewOriginRetry(t *testing.T) {
	for _, question := range []string{"Which blockers remain?", "/new", "/help"} {
		t.Run(question, func(t *testing.T) { checkReviewOriginRetry(t, question) })
	}
}

func checkReviewOriginRetry(t *testing.T, question string) {
	m, err := mod.PromptWorkflow("private workflow instructions")
	if err != nil {
		t.Fatal(err)
	}

	m.ID, m.Name, m.ReviewQuestion = "daily", "Daily", question
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
	w.prefs.Agent = "codex"
	calls := make(chan agent.Request, 2)
	w.parallel.stream = func(_ context.Context, r agent.Request, _ func(string)) error {
		calls <- r
		return errors.New("interrupted")
	}
	typeText(w, "private release target")
	keyboard(w, tcell.KeyEnter)
	w.draft.set("private draft")
	w.attachment = "private attachment"
	w.paint(composerScreen(t, 120, 36))
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Review workflow question")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Ask agents" || w.query.text() != question || !w.parallel.form.include || !strings.Contains(w.parallel.form.context.body, "private release target") {
		t.Fatal("expected preset with rendered context", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyBacktab)
	typeText(w, " ")
	if w.parallel.form.include {
		t.Fatal("expected unchecked context")
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, question) || strings.Contains(w.question, "private") || len(calls) != 0 {
		t.Fatal("expected isolated question approval", w.notice)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	thread := w.parallel.session("codex")
	if len(calls) != 1 || thread.failed == nil || w.active().Agent != "codex" {
		t.Fatal("expected failed fake request", w.notice)
	}
	if got := (<-calls).Prompt; got != (sideRequest{text: question, isolated: true}).prompt(nil) || strings.Contains(got, "private") {
		t.Fatal("expected only the exact preset without context")
	}
	keyboard(w, tcell.KeyCtrlY)
	if thread.draft.text() != question {
		t.Fatal("expected original question restored")
	}
	history := len(thread.history)
	changed := strings.Replace(saved.Source, question, "Who verifies the fix?", 1)
	if err := os.WriteFile(saved.Path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	if saved.Current() {
		t.Fatal("expected changed preset")
	}
	keyboard(w, tcell.KeyEnter)
	finishSideRequests(t, w)
	if len(thread.history) != history || w.menu != "" || len(calls) != 0 || thread.draft.text() != question || w.confirm != nil || !strings.Contains(strings.ToLower(w.notice), "changed") {
		t.Fatalf("stale preset retry made %d extra calls, notice %q", len(calls), w.notice)
	}
}
