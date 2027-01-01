package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSavedDashboardMenu(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.draft.set("unrelated note")
	w.menuAt("Mods")
	manageOption(t, w, dashboardLibrary)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	text := screenText(s)
	for _, part := range []string{"Search", "Quality", "Enter Manage"} {
		if !strings.Contains(text, part) {
			t.Fatal(part, text)
		}
	}
	typeText(w, "missing")
	w.paint(s)
	if !strings.Contains(screenText(s), "No matches") || strings.Contains(screenText(s), "Enter Manage") {
		t.Fatal(screenText(s))
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "uali")
	keyboard(w, tcell.KeyEnter)
	if w.menu != modDetailMenu || w.mods.path != e.Path || w.draft.text() != "unrelated note" || len(w.mods.library) != 0 {
		t.Fatal(w.menu, w.notice)
	}
}

func TestEmptyDashboardMenu(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	w.mods.entries = nil
	w.browseSavedDashboards()
	s := composerScreen(t, 40, 14)
	w.paint(s)
	text := screenText(s)
	if !strings.Contains(text, "No available dashboards") || strings.Contains(text, "Search") || strings.Contains(text, "Enter Manage") {
		t.Fatal(text)
	}
}
