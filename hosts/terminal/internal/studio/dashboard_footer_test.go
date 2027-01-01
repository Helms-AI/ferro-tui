package studio

import (
	"strings"
	"testing"
)

func TestDashboardContextFooter(t *testing.T) {
	for _, pane := range []string{"mod", "tools", "chat"} {
		w, _ := editDashboardFixture(t, pane)
		s := composerScreen(t, 40, 14)
		w.paint(s)
		if !strings.Contains(screenText(s), "/ Edit with Chat") {
			t.Errorf("missing %s shortcut", pane)
		}
		for n := 40; n < 144; n++ {
			label := w.footer(n)
			if width(label) > n-2 || !strings.Contains(label, "/ Edit with Chat") {
				t.Errorf("%s %d %s", pane, n, label)
				break
			}
		}
		w.agents = nil
		w.paint(s)
		if strings.Contains(w.footer(100), "Edit with Chat") {
			t.Error("unavailable edit advertised")
		}
	}
}
