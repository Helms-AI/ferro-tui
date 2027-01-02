package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestLayoutShortcutPreservesPrivateStatus(t *testing.T) {
	for _, via := range []string{"picker", "palette", "current"} {
		t.Run(via, func(t *testing.T) {
			w, _, _ := statusInputFixture(t)
			t.Cleanup(w.mods.stop)
			w.name = "Chat"
			typeText(w, "temporary")
			original := w.active().state.statusForm
			switch via {
			case "picker":
				w.menuAt(savedLayoutsMenu)
				keyboard(w, tcell.KeyF3)
			case "palette":
				w.menuAt("Commands")
				for _, row := range w.options() {
					if row.label == "Open Project" {
						row.choose()
						break
					}
				}
			case "current":
				keyboard(w, tcell.KeyF2)
			}
			if via != "current" {
				if w.confirm == nil {
					t.Fatal("missing switch review", w.name)
				}
				typeText(w, "n")
			}
			if w.name != "Chat" || w.active().state == nil || w.active().state.statusForm != original || w.draft.text() != "unsent" {
				t.Fatal("private form or composer lost")
			}
		})
	}
}
