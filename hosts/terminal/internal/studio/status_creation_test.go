package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestCreateStatusBinding(t *testing.T) {
	w, _ := paneChatFixture(t)
	w.prefs.ModDirectory = t.TempDir()
	const request = "Build a status report form in Status"
	w.draft.set(request)
	w.submit()
	if !w.localDashboardRequest(request) || w.menu != builderMenu || w.mods.builder.preview.entry.Title != "Status report" {
		t.Fatal("missing local preview", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	s := composerScreen(t, 100, 30)
	w.paint(s)
	if w.menu != wizardMenu || !strings.Contains(screenText(s), "Review Status binding after save") {
		t.Fatal(w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	if w.menu != "Bind Status" || w.prefs.Panes["status"].active() || w.options()[w.choice].label != "Status report" {
		t.Fatal(w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	saved, err := loadSettings(w.config)
	if err != nil || saved.Panes["status"].Form != "status-report" || saved.Panes["status"].Dashboard != "" || w.confirm != nil || w.busy != "" {
		t.Fatal(err, w.notice)
	}
}
