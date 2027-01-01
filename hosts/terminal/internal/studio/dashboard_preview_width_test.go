package studio

import (
	"strings"
	"testing"
)

func TestDashboardPreviewExplainsStacking(t *testing.T) {
	w, m := templatePreviewFixture(t)
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	s := composerScreen(t, 40, 14)
	for _, size := range []struct {
		cols    int
		stacked bool
	}{{40, true}, {49, false}, {84, true}, {110, false}, {40, true}} {
		s.SetSize(size.cols, 14)
		w.paint(s)
		text := screenText(s)
		if strings.Contains(text, "Stacked to fit this pane") != size.stacked || !strings.Contains(text, "Build") || !strings.Contains(text, "Tests") {
			t.Errorf("incorrect preview at %d columns", size.cols)
		}
	}
}
