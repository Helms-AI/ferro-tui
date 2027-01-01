package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestDashboardSectionHint(t *testing.T) {
	for i, want := range []string{"Add Tool Readiness as a section", "Add Project Pulse as a section", "Add Tool Readiness as a section"} {
		w, _ := templatePreviewFixture(t)
		w.draft.set("/mod templates")
		w.submit()
		for j := 0; j < i; j++ {
			keyboard(w, tcell.KeyDown)
		}
		keyboard(w, tcell.KeyEnter)
		keyboard(w, tcell.KeyTab)
		s := composerScreen(t, 40, 14)
		w.paint(s)
		if !strings.Contains(screenText(s), want) {
			t.Log(screenText(s))
			t.Errorf("template %d missing %s", i, want)
		}
	}
}
