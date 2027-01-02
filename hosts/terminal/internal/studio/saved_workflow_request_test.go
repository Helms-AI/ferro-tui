package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSavedWorkflowListGuidance(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	const request = "Build a form named Daily using saved workflows Weekly."
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || w.draft.text() != request || !strings.Contains(w.notice, "saved workflows") {
		t.Fatal("missing saved workflow guidance", w.notice)
	}
}
