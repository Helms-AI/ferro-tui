package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestStarterGuideChangedComposer(t *testing.T) {
	for _, key := range []tcell.Key{tcell.KeyEnter, tcell.KeyTab} {
		w, _ := templatePreviewFixture(t)
		w.layout, w.focus = node{Pane: "chat"}, 0
		w.draft.set("Show starter templates")
		keyboard(w, tcell.KeyEnter)
		if w.menu != "Starter templates" {
			t.Fatal("missing starter templates")
		}
		typeText(w, "workflow")
		if len(w.options()) != 4 {
			t.Fatal("workflow filter")
		}
		w.draft.set("unsent")
		keyboard(w, key)
		if w.menu != "Starter templates" || w.draft.text() != "unsent" || w.mods.builder.history.Revision() != 0 || w.notice == "" {
			t.Fatal("changed composer was ignored")
		}
	}
}
