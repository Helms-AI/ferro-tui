package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestCopyDashboardFromManage(t *testing.T) {
	w, e := offlineRevisionFixture(t, "mod")
	w.draft.set("my unrelated draft")
	w.mods.path = e.Path
	w.menuAt(modDetailMenu)
	manageOption(t, w, "Copy dashboard")
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "Name for new dashboard") {
		t.Fatal(screenText(s))
	}
	typeText(w, "Release Pulse")
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || w.mods.builder.original != nil || w.mods.builder.preview.entry.Title != "Release Pulse" || w.draft.text() != "my unrelated draft" {
		t.Fatal("incorrect copy", w.menu, w.notice)
	}
}
