package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestStatusEditRoute(t *testing.T) {
	w, e, _ := statusInputFixture(t)
	t.Cleanup(w.mods.stop)
	w.layout = node{Pane: "chat"}
	const ask = "Edit my Status form"
	for _, msg := range []string{ask, "Customize the Status pane form", ask + " then run tests"} {
		if !w.localDashboardRequest(msg) || w.draft.text() != "unsent" || w.attachment != "private" || w.menu != "" {
			t.Errorf("follow-up must hold %q locally", msg)
		}
	}
	w.draft.set("/mod forms")
	w.submit()
	typeText(w, "Edit bound form")
	if len(w.options()) != 1 || w.options()[0].detail != e.ID {
		t.Fatal("missing bound form example")
	}
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != ask {
		t.Fatal(w.draft.text())
	}
	delete(w.prefs.Panes, "status")
	w.submit()
	if w.mods.builder.original != nil || w.notice == "" || w.draft.text() != ask || w.busy != "" || w.attachment != "private" {
		t.Fatal("stale selection", w.notice)
	}
}
