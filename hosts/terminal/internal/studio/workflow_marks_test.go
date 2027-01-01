package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowStarterMarkLimit(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Create a workflow called Release from a template")
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 90, 24)
	w.paint(s)
	if !strings.Contains(screenText(s), "Tab Mark") {
		t.Fatal("missing workflow mark hint")
	}
	for _, title := range []string{"mission-planning", "greeting", "status-report", "pull-request-review"} {
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, title)
		keyboard(w, tcell.KeyTab)
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.history.Revision() != 2 || len(b.preview.entry.Fields) != 11 || len(b.preview.entry.Commands) != 1 || b.preview.entry.Commands[0].Action != "render" {
		t.Fatal("expected combined workflow", w.menu, w.notice)
	}
}
