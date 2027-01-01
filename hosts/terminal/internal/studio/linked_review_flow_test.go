package studio

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestLinkedReviewFlow(t *testing.T) {
	t.Run("standalone", func(t *testing.T) { checkLinkedReviewFlow(t, false) })
	t.Run("bound", func(t *testing.T) { checkLinkedReviewFlow(t, true) })
}
func checkLinkedReviewFlow(t *testing.T, bound bool) {
	m, err := mod.PromptWorkflow("Review release readiness")
	if err != nil || m.SchemaVersion != 1 {
		t.Fatal("expected schema 1 prompt workflow", err)
	}
	m.ID, m.Name = "daily", "Daily"
	const question = "Which blockers could prevent release and how can we verify them?"
	m.ReviewQuestion = question
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	desk, err := mod.Dashboard("Desk", []mod.Component{{Kind: "text", Value: "private dashboard text"}, {Kind: "navigate", Value: "workflow:daily"}})
	if err != nil {
		t.Fatal(err)
	}
	desk.ID, desk.Name = "desk", "Desk"
	if err := w.modCatalog().Create(t.TempDir(), desk); err != nil {
		t.Fatal(err)
	}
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

	if !strings.Contains(brief, "@release.ferro") {
		t.Fatal("expected rendered workflow", w.notice)
	}
	if bound {
		w.layout, w.focus = node{Pane: "tools"}, 0
		w.prefs.Panes = map[string]paneBinding{"tools": {Dashboard: desk.ID, Path: w.modNamed(desk.ID).Path}}
	} else if !w.openMod(desk.ID) {
		t.Fatal("expected dashboard", w.notice)
	}
	w.zoom = true
	screen := composerScreen(t, 140, 42)
	w.paint(screen)
	origin := w.active()
	view := origin.dashboardFor(w.modNamed(desk.ID))
	selected := func() {
		t.Helper()
		if i := view.selection(); w.editableDashboard(origin) != w.modNamed(desk.ID) || i < 0 || !view.visible(view.cells[i]) || view.cells[i].action != "workflow:daily" {
			t.Fatal("expected selected visible Daily link", w.notice)
		}
	}
	selected()
	const request = "private Chat draft"
	w.draft.set(request)
	w.attachment = "private notes"
	w.history = []turn{{who: "You", body: "private history"}}
	check := func() {
		t.Helper()
		if calls.Load() != 0 || w.parallel.busy() || w.busy != "" || w.active() != origin || w.mods.forms[saved.ID].result != brief || w.draft.text() != request || w.attachment != "private notes" || len(w.history) != 1 || w.history[0].body != "private history" || !saved.Current() {
			t.Fatal("unexpected dispatch or changed Chat or workflow", w.notice)
		}
	}
	keyboard(w, tcell.KeyCtrlP)
	const action = "Review linked workflow"
	typeText(w, action)
	if rows := w.options(); w.menu != "Commands" || len(rows) != 1 || !strings.HasPrefix(rows[0].label, action) {
		t.Fatal("expected review action for selected workflow link", w.menu, w.notice)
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
		t.Fatal("cancel should return to dashboard")
	}
	w.paint(screen)
	selected()
}
