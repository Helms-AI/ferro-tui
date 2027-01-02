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

func renderedMission(t *testing.T) (*workspace, mod.Entry, string, *atomic.Int32) {
	t.Helper()
	m, err := mod.PromptWorkflow("Plan offline search")
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "daily", "Daily"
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
	typeText(w, "@missing.ferro")
	keyboard(w, tcell.KeyEnter)
	brief := w.mods.forms[saved.ID].result
	if !strings.Contains(brief, "@missing.ferro") {
		t.Fatal("expected rendered Daily brief", w.notice)
	}
	return w, saved, brief, &calls
}

func checkMissionReview(t *testing.T, w *workspace, brief string, calls *atomic.Int32) {
	t.Helper()
	f := w.parallel.form
	if w.menu != "Ask agents" || w.confirm != nil || !f.selected["codex"] || !f.selected["claude"] || calls.Load() != 0 {
		t.Fatal("expected unsent two-agent mission editor", w.menu, w.notice)
	}
	prompt := w.query.text()
	if !f.include || f.context.body != brief || !strings.Contains(prompt, "Plan only.") || !strings.Contains(prompt, "- [ ]") || strings.Contains(prompt, "private") || strings.Contains(prompt, "@missing.ferro") {
		t.Fatal("expected editable planning instructions and separate exact brief context")
	}
	const edit = "Include recovery steps."
	typeText(w, " "+edit)
	edited := w.query.text()
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, edit) || !strings.Contains(w.question, "@missing.ferro") || strings.Contains(w.question, "private") || calls.Load() != 0 {
		t.Fatal("expected separate send review with edits and workflow context", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "Ask agents" || w.confirm != nil || w.query.text() != edited || w.parallel.form.context.body != brief {
		t.Fatal("cancel lost edited question or brief")
	}
	keyboard(w, tcell.KeyEscape)
}

func TestWorkflowMissionFromChat(t *testing.T) {
	w, saved, brief, calls := renderedMission(t)
	keyboard(w, tcell.KeyF2)
	const request = "Plan a mission with Codex and Claude Code using workflow Daily"
	w.draft.set(request)
	w.attachment = "private notes"
	w.history = []turn{{who: "You", body: "private history"}}
	keyboard(w, tcell.KeyEnter)
	if !w.localDashboardRequest(request) {
		t.Fatal("mission escaped local routing")
	}
	checkMissionReview(t, w, brief, calls)
	if w.menu != "" || w.draft.text() != request || w.attachment != "private notes" || len(w.history) != 1 || calls.Load() != 0 || w.parallel.busy() || w.busy != "" || !saved.Current() {
		t.Fatal("cancel dispatched work or changed the original Chat or workflow", w.notice)
	}
}
