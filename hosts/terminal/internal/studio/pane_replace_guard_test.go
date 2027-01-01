package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestReplaceProjectExplorerGuards(t *testing.T) {
	const request = "Replace the current project explorer with dashboard pulse"
	for _, mode := range []string{"stale before submit", "changed during review", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			w, e := paneChatFixture(t)
			change := func() {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "stale before submit" {
				change()
			}
			typeText(w, request)
			keyboard(w, tcell.KeyEnter)
			assertPaneChatLocal(t, w)
			if mode == "stale before submit" {
				if w.menu != "" || w.notice == "" {
					t.Fatal("stale dashboard staged", w.menu, w.notice)
				}
			} else {
				if rows := w.options(); w.menu != "Bind Project" || w.choice >= len(rows) || rows[w.choice].label != e.Title || w.prefs.Panes["files"].active() {
					t.Fatal("missing Project binding review", w.menu, w.notice)
				}
				if mode == "cancel" {
					keyboard(w, tcell.KeyEscape)
					if w.menu == "Bind Project" {
						t.Fatal("review did not close")
					}
				} else {
					change()
					keyboard(w, tcell.KeyEnter)
					if w.notice == "" {
						t.Fatal("missing stale selection warning")
					}
				}
			}
			assertPaneChatLocal(t, w)
			if strings.Contains(w.notice, e.Path) || strings.Contains(w.notice, "private context") || strings.Contains(w.notice, e.Name) {
				t.Fatal("notice disclosed local data")
			}
			saved, err := loadSettings(w.config)
			if err != nil || saved.Panes["files"].active() || w.prefs.Panes["files"].active() || w.draft.text() != request {
				t.Fatal("binding changed or draft lost", err, w.notice)
			}
		})
	}
}
