package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestCustomStatusPlacement(t *testing.T) {
	for _, tc := range []struct{ suffix, pane string }{{" in the Status pane.", "status"}, {"", ""}} {
		w, _ := paneChatFixture(t)
		const request = "Create me a form named Release with text fields Branch, Owner"
		w.draft.set(request + tc.suffix)
		keyboard(w, tcell.KeyEnter)
		b := &w.mods.builder
		m, ok := b.history.Current()
		if !ok || b.reviewPane != tc.pane || len(m.Fields) != 2 || m.Fields[1].Label != "Owner" {
			t.Error("placement became part of the label", tc.suffix, w.menu, w.notice)
		}
	}
}
