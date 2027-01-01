package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestReplacePaneFromChat(t *testing.T) {
	for _, pane := range builtins {
		t.Run(pane.Label, func(t *testing.T) {
			w, e := paneChatFixture(t)
			request := "Replace the " + pane.Label + " pane with dashboard pulse"
			if pane.ID == "files" {
				request = "Replace the current project explorer with dashboard Private name"
			}
			if !w.localDashboardRequest(request) {
				t.Fatal("missing local route")
			}
			w.draft.set(request)
			w.submit()
			assertPaneChatLocal(t, w)
			if w.menu != "Bind "+pane.Label || w.prefs.Panes[pane.ID].active() || w.options()[w.choice].label != e.Title {
				t.Fatal(w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			saved, err := loadSettings(w.config)
			if err != nil || saved.Panes[pane.ID] != (paneBinding{Dashboard: e.ID, Path: e.Path}) {
				t.Fatal(err, w.notice)
			}
			assertPaneChatLocal(t, w)
			if pane.ID != "files" {
				return
			}
			keyboard(w, tcell.KeyEscape)
			w.draft.set("Restore the built-in project explorer")
			w.submit()
			if w.menu != "Bind Project" || w.choice != 0 || !w.prefs.Panes["files"].active() {
				t.Fatal(w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			saved, err = loadSettings(w.config)
			if err != nil || saved.Panes["files"].active() {
				t.Fatal(err, w.notice)
			}
			assertPaneChatLocal(t, w)
		})
	}
}
