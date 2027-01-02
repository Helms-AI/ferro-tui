package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestThemeGallerySmall(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.config = t.TempDir()
	p.screen.SetSize(40, 14)
	w.draft.set("Show themes")
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	if w.menu != "Preview theme" || len(w.options()) != len(spec.Themes) || !w.localDashboardRequest("Show themes") {
		t.Fatal("missing local preview menu", w.menu, w.notice)
	}
	for _, s := range []string{"High Contrast", "Ready", "Warning", "Error", "Enter Apply", "Esc Cancel"} {
		if !strings.Contains(screenText(p.screen), s) {
			t.Fatal("missing", s, screenText(p.screen))
		}
	}
	w.draft.set("new draft")
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "new draft" {
		t.Fatal("changed prompt lost")
	}
	for _, s := range []string{"Show themes in the essay", "How do I preview theme Cobalt?", "Preview theme.css in Chrome"} {
		if w.localDashboardRequest(s) {
			t.Fatal("unrelated prose", s)
		}
	}
}
