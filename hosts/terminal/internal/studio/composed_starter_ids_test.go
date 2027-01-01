package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestComposedStarterIDs(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	w.draft.set("Please build me a form named Review using templates mission-planning, pull-request-review, and status-report.")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.history.Revision() != 2 || len(b.preview.entry.Fields) != 10 || b.preview.entry.Fields[7].ID != "subject" {
		t.Fatal("expected three bundled forms", w.notice)
	}
}
