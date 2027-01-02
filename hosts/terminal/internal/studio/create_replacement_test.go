package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestCreateReplacementReview(t *testing.T) {
	for _, apply := range []bool{true, false} {
		w, _ := templatePreviewFixture(t)
		w.layout, w.focus = node{Pane: "chat"}, 0
		w.draft.set("Replace the current project explorer with something better")
		w.submit()
		if w.menu != builderMenu {
			t.Fatal("not in local builder", w.menu, w.notice)
		}
		keyboard(w, tcell.KeyTab)
		typeText(w, "Add the last test result")
		keyboard(w, tcell.KeyEnter)
		keyboard(w, tcell.KeyCtrlS)
		screen := composerScreen(t, 100, 28)
		w.paint(screen)
		if !strings.Contains(screenText(screen), "Review Project binding after save") || w.prefs.Panes["files"].active() {
			t.Fatal(screenText(screen))
		}
		keyboard(w, tcell.KeyEnter)
		finishRevisionScan(t, w)
		e := w.modNamed("project-explorer")
		if e == nil || !e.Current() || e.ChatEnabled || w.menu != "Bind Project" || w.options()[w.choice].label != e.Title || w.prefs.Panes["files"].active() || len(w.layout.leaves()) != 1 || !strings.Contains(e.Source, "run.test") {
			t.Fatal(w.menu, w.notice)
		}
		if apply {
			keyboard(w, tcell.KeyEnter)
		} else {
			keyboard(w, tcell.KeyEscape)
		}
		saved, err := loadSettings(w.config)
		if err != nil || saved.Panes["files"].active() != apply || !e.Current() {
			t.Fatal(err, w.notice)
		}
	}
}
