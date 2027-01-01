package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestThemeLinkGuards(t *testing.T) {
	for _, mode := range []string{"cancel", "stale"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Appearance", []mod.Component{{Kind: "navigate", Value: "themes.preview"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "appearance", "Appearance"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.draft.set("private draft")
			w.attachment = "private notes"
			original := w.prefs.Theme
			w.paint(composerScreen(t, 80, 26))
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			if mode == "stale" {
				if w.menu != "" || w.notice == "" {
					t.Fatal("stale dashboard link was not rejected", w.menu, w.notice)
				}
			} else {
				if w.menu == "" || len(w.options()) != len(spec.Themes) {
					t.Fatal("missing theme picker", w.menu, w.notice)
				}
				keyboard(w, tcell.KeyDown)
				keyboard(w, tcell.KeyEscape)
			}
			if w.menu != "" || w.prefs.Theme != original || w.draft.text() != "private draft" || w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" || w.confirm != nil {
				t.Fatal("theme link changed preferences, consumed Chat or dispatched work")
			}
		})
	}
}
