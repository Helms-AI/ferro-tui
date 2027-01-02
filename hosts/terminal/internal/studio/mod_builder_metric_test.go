package studio

import (
	"errors"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestLocalMetricPreviewAndKeep(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.Dashboard("Quality", []mod.Component{{Kind: "text", Value: "Latest results"}})
	if err != nil || !w.previewDashboardTemplate(m) {
		t.Fatal("missing offline preview", err, w.notice)
	}
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	change := func(text string, count int) {
		t.Helper()
		typeText(w, text)
		keyboard(w, tcell.KeyEnter)
		if len(b.preview.entry.View) != count || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || b.instruction.text() != "" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 {
			t.Fatal("local edit did not update only preview", text, w.notice)
		}
	}
	change("Add the last test result", 2)
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Metrics 0 → 1") || b.preview.entry.View[1].Binding != "run.test" {
		t.Fatal("missing change receipt", screenText(screen))
	}
	change("Undo", 1)
	change("Redo", 2)
	typeText(w, "Keep it under Tools")
	keyboard(w, tcell.KeyEnter)
	if w.menu != wizardMenu || w.modNamed("quality") != nil {
		t.Fatal("save needs review")
	}
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	e := w.modNamed("quality")
	if e == nil || len(e.View) != 2 || e.View[1].Binding != "run.test" || e.Menu != "Tools" || e.ChatEnabled || w.busy != "" || len(w.runs.latest) != 0 || w.draft.text() != "private draft" {
		t.Fatal("offline metric was not kept privately", w.notice)
	}
}

func TestLocalMetricRetry(t *testing.T) {
	w, m := templatePreviewFixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	_, err := mod.Dashboard("Invalid", []mod.Component{{Kind: "metric", Binding: "invalid"}})
	if !errors.As(err, &b.issue) {
		t.Fatal("expected diagnostic", err)
	}
	typeText(w, "Add run.test")
	keyboard(w, tcell.KeyEnter)
	if b.stage != builderChat || b.history.Revision() != 1 || b.instruction.text() != "Add run.test" || len(b.turns) != 0 || b.request.Prompt != "" || w.notice == "" {
		t.Fatal("duplicate metric must preserve instruction and draft without provider review", w.notice)
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Add run.check")
	keyboard(w, tcell.KeyEnter)
	if b.issue != nil || b.history.Revision() != 2 || len(b.turns) != 1 || b.stage != builderChat || b.replies != nil || b.request.Prompt != "" || b.instruction.text() != "" || w.confirm != nil || w.busy != "" {
		t.Fatal("local correction did not clear the diagnostic", w.notice)
	}
	typeText(w, "Add run.test and then run tests")
	keyboard(w, tcell.KeyEnter)
	if b.stage != builderReview || b.history.Revision() != 2 || b.replies != nil || !strings.Contains(b.request.Prompt, `"binding":"run.check"`) {
		t.Fatal("ambiguous follow-up must review current draft")
	}
}

func TestLocalMetricDoesNotInterceptForms(t *testing.T) {
	w, e := revisionFixture(t, previewExample())
	if !w.reviseMod(e) {
		t.Fatal(w.notice)
	}
	typeText(w, "Add run.test")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.stage != builderReview || b.history.Revision() != 1 || b.replies != nil || !strings.Contains(b.request.Prompt, "Add run.test") {
		t.Fatal("metric request hijacked form edit")
	}
}
