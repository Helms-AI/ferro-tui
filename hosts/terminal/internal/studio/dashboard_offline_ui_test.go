package studio

import (
	"strings"
	"testing"
)

func TestOfflineDashboardAffordances(t *testing.T) {
	for _, pane := range []string{"tools", "mod"} {
		w, e := editDashboardFixture(t, pane)
		w.agents = nil
		s := composerScreen(t, 40, 14)
		w.paint(s)
		if !strings.Contains(screenText(s), "/ Edit locally") {
			t.Errorf("%s lost offline edit", pane)
		}
		w.mods.path = e.Path
		w.menuAt(modDetailMenu)
		w.paint(s)
		if !strings.Contains(screenText(s), "Edit locally") {
			t.Error("no local edit from F9")
			continue
		}
		manageOption(t, w, "Edit locally")
		w.paint(s)
		if text := screenText(s); !strings.Contains(text, "Offline") || !strings.Contains(text, "Add the file count") {
			t.Error(text)
		}
	}
}
