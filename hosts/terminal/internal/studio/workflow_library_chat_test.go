package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestBrowseWorkflowLibrary(t *testing.T) {
	w, e := workflowLookupFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Show my saved workflows"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Saved workflows" || !w.localDashboardRequest(request) {
		t.Fatal("missing local picker", w.notice)
	}
	s := composerScreen(t, 40, 14)
	typeText(w, "missing")
	w.paint(s)
	if len(w.options()) != 0 || strings.Contains(screenText(s), "Enter Open") {
		t.Fatal("empty result actions", screenText(s))
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "brief")
	w.paint(s)
	if !strings.Contains(screenText(s), "Weekly Review") || !strings.Contains(screenText(s), "Enter Open") || strings.Contains(screenText(s), "private instructions") {
		t.Fatal("missing searchable metadata", screenText(s))
	}
	keyboard(w, tcell.KeyEnter)
	if w.active().Mod != e.ID || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) > 0 || len(w.runs.latest) != 0 {
		t.Fatal("workflow not focused locally", w.notice)
	}
}

func TestNoSavedWorkflows(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("/mod workflows")
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "No available workflows") || !strings.Contains(screenText(s), "/mod forms") || w.filterMenu() {
		t.Fatal(screenText(s))
	}
}
