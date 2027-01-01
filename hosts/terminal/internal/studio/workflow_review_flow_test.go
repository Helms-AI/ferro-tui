package studio

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowReviewFlow(t *testing.T) {
	m, err := mod.PromptWorkflow("Review release readiness")
	if err != nil || m.SchemaVersion != 1 {
		t.Fatal("expected schema 1 prompt workflow", err)
	}
	m.ID, m.Name = "release-gate", "Release gate"
	const question = "Which blockers could prevent release and how can we verify them?"
	if err := json.Unmarshal([]byte(`{"review_question":"`+question+`"}`), &m); err != nil {
		t.Fatal(err)
	}
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}})
	w.prefs.Agent = "codex"
	var calls atomic.Int32
	w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
	typeText(w, "@release.ferro")
	keyboard(w, tcell.KeyEnter)
	brief := w.mods.forms[saved.ID].result
	origin := w.active()
	if !strings.Contains(brief, "@release.ferro") || origin.Mod != saved.ID {
		t.Fatal("expected rendered workflow", w.notice)
	}
	const request = "private unsent Chat draft"
	w.draft.set(request)
	w.attachment = "private notes"
	w.history = []turn{{who: "You", body: "private history"}}
	check := func() {
		t.Helper()
		if calls.Load() != 0 || w.parallel.busy() || w.busy != "" || w.active() != origin || w.mods.forms[saved.ID].result != brief || w.draft.text() != request || w.attachment != "private notes" || len(w.history) != 1 || w.history[0].body != "private history" || !saved.Current() {
			t.Fatal("unexpected dispatch or changed Chat or workflow", w.notice)
		}
	}
	w.paint(composerScreen(t, 120, 36))
	keyboard(w, tcell.KeyCtrlP)
	const action = "Review workflow question"
	typeText(w, action)
	if rows := w.options(); w.menu != "Commands" || len(rows) != 1 || rows[0].label != action {
		t.Fatal("missing declared workflow review action", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	check()
	f := w.parallel.form
	if w.menu != "Ask agents" || w.confirm != nil || w.query.text() != question || !f.include || f.context.body != brief || !f.selected["codex"] || !f.selected["claude"] {
		t.Fatal("expected editable question and separate exact brief", w.menu, w.notice)
	}
	const edit = " Include rollback checks."
	typeText(w, edit)
	if w.query.text() != question+edit {
		t.Fatal("workflow question is not editable")
	}
	keyboard(w, tcell.KeyEnter)
	check()
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, question+edit) || !strings.Contains(w.question, "@release.ferro") || strings.Contains(w.question, "private") {
		t.Fatal("expected separate send approval with only edited question and rendered context", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "Ask agents" || w.confirm != nil || w.query.text() != question+edit || w.parallel.form.context.body != brief {
		t.Fatal("cancel lost edited question or brief")
	}
	keyboard(w, tcell.KeyEscape)
	check()
	if w.menu != "" || w.confirm != nil {
		t.Fatal("cancel should return to workflow")
	}
}
