package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardDependencyEmpty(t *testing.T) {
	w := taskShortcutFixture(t)
	keyboard(w, tcell.KeyEscape)
	const ask = "Show dependencies for dashboard Desk"
	w.draft.set(ask)
	keyboard(w, tcell.KeyEnter)
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	if w.menu != "Dashboard dependencies" || !strings.Contains(screenText(screen), "No Mod dependencies") || strings.Contains(w.footer(40), "Enter") || !w.localDashboardRequest(ask) {
		t.Fatal("expected local empty view", w.menu, w.notice)
	}
}
