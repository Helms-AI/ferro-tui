package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestUnnamedLayoutEditGuard(t *testing.T) {
	for _, route := range []string{"palette", "F3"} {
		for _, state := range []string{"temporary", "split"} {
			t.Run(route+"/"+state, func(t *testing.T) {
				w, e := withMod(t, previewExample(), nil)
				t.Cleanup(w.mods.stop)
				if w.name != "" || w.active().Mod != e.ID {
					t.Fatal("expected a temporary Mod view")
				}
				w.draft.set("unsent")
				w.attachment = "private"
				openProject := func() {
					t.Helper()
					if route == "F3" {
						keyboard(w, tcell.KeyF3)
						return
					}
					keyboard(w, tcell.KeyCtrlP)
					typeText(w, "Open Project")
					if rows := w.options(); len(rows) != 1 || rows[0].label != "Open Project" {
						t.Fatal("expected Project layout in command palette")
					}
					keyboard(w, tcell.KeyEnter)
				}
				if state == "split" {
					before := len(w.layout.leaves())
					keyboard(w, tcell.KeyCtrlB)
					focus := w.active()
					if len(w.layout.leaves()) != before+1 || w.name != "" || focus.Pane != "tools" {
						t.Fatal("failed to split temporary layout", w.notice)
					}
					openProject()
					if w.confirm == nil || !strings.Contains(w.question, "Project") || w.name != "" || w.active() != focus {
						t.Fatal("edited unnamed layout switched without review", w.name, w.question)
					}
					keyboard(w, tcell.KeyEscape)
					if w.confirm != nil || w.name != "" || len(w.layout.leaves()) != before+1 || w.active() != focus || w.draft.text() != "unsent" || w.attachment != "private" {
						t.Fatal("cancel lost the split, focus or Chat context")
					}
					openProject()
					if w.confirm == nil {
						t.Fatal("cancel cleared pending layout edits")
					}
					typeText(w, "y")
				} else {
					openProject()
				}
				if w.confirm != nil || w.menu != "" || w.name != "Project" || w.draft.text() != "unsent" || w.attachment != "private" {
					t.Fatal("expected navigation to Project with intact Chat context", w.name, w.menu, w.question)
				}
			})
		}
	}
}
