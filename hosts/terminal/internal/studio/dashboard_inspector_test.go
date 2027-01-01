package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardOutlineManage(t *testing.T) {
	w, e := offlineRevisionFixture(t, "mod")
	w.mods.path = e.Path
	w.menuAt(modDetailMenu)
	manageOption(t, w, "Explain dashboard")
	s := composerScreen(t, 40, 14)
	w.paint(s)
	text := screenText(s)
	for _, part := range []string{"Quality", "Build project", "Action button", "Esc Back"} {
		if !strings.Contains(text, part) {
			t.Fatal(part, text)
		}
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != modDetailMenu {
		t.Fatal("lost Manage Mod")
	}
}

func TestDashboardOutlineExpires(t *testing.T) {
	w, e := offlineRevisionFixture(t, "mod")
	w.inspectDashboard(e)
	w.mods.entries[0].Digest = "changed"
	s := composerScreen(t, 40, 14)
	w.paint(s)
	text := screenText(s)
	if !strings.Contains(text, "Dashboard changed") || strings.Contains(text, "Build project") {
		t.Fatal(text)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" {
		t.Fatal("did not return to Chat")
	}
}
