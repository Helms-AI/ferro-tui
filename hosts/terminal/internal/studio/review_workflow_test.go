package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestLocalPRWorkflow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("/mod forms")
	w.submit()
	typeText(w, "pull request")
	if len(w.options()) != 1 {
		t.Fatal("missing guide entry")
	}
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "Build me a pull request review workflow" || !w.localDashboardRequest(w.draft.text()) {
		t.Fatal(w.draft.text())
	}
	w.submit()
	b := &w.mods.builder
	if w.menu != builderMenu || b.history.Revision() != 1 || b.preview.entry.Title != "Pull request review" || len(b.preview.entry.Fields) != 3 || b.request.Prompt != "" {
		t.Fatal("missing preview", w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.modNamed("pull-request-review") != nil {
		t.Fatal("registered before review")
	}
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	if w.active().Mod != "pull-request-review" {
		t.Fatal("not installed", w.notice, w.active().Mod)
	}
	typeText(w, "feature/orders")
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyRight)
	keyboard(w, tcell.KeyDown)
	typeText(w, "Verify retries")
	keyboard(w, tcell.KeyEnter)
	if w.attachment != "" || w.busy != "" || w.confirm != nil || len(w.runs.latest) > 0 {
		t.Fatal("render escaped the form")
	}
	keyboard(w, tcell.KeyCtrlG)
	for _, want := range []string{"feature/orders", "Regression risk", "Verify retries"} {
		if !strings.Contains(w.attachment, want) || len(w.history) != 0 || w.busy != "" {
			t.Fatal("brief was not staged", w.notice, w.attachment)
		}
	}
}

func TestLocalNamedPRWorkflow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.draft.set("Create a PR review form called Release gate")
	w.submit()
	if w.menu != builderMenu || w.mods.builder.preview.entry.Title != "Release gate" {
		t.Fatal(w.notice)
	}
}
