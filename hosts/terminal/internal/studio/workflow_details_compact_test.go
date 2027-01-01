package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowDetailsCompact(t *testing.T) {
	w, _ := workflowLookupFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.browseSavedWorkflows()
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "Tab Details") {
		t.Fatal("missing details hint")
	}
	keyboard(w, tcell.KeyTab)
	w.paint(s)
	text := screenText(s)
	for _, part := range []string{"Weekly Review", "Enter Open", "Esc Back", "Render only"} {
		if !strings.Contains(text, part) {
			t.Error("missing", part, text)
		}
	}
	if strings.Contains(text, "private") || strings.Contains(text, "Adds fields") || strings.Contains(text, "Agent question") {
		t.Fatal("details exposed private content or unavailable actions")
	}
}
