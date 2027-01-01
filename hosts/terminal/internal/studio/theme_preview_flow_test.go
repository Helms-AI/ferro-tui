package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestThemePreviewFlow(t *testing.T) {
	w := fixture(t)
	w.config = t.TempDir()
	w.agents = nil
	w.prefs.Agent = "offline"
	w.prefs.Theme = "ferro"
	w.persist()
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Preview theme Cobalt"
	w.draft.set(request)
	w.attachment = "private notes"
	screen := composerScreen(t, 110, 32)
	check := func(displayed, stored, draft string) {
		t.Helper()
		w.paint(screen)
		cells, _, _ := screen.GetContents()
		_, bg, _ := cells[0].Style.Decompose()
		expected := w.prefs
		expected.Theme = displayed
		if bg != tcell.GetColor(expected.palette().Canvas) {
			t.Fatalf("expected %s canvas, got %v", displayed, bg)
		}
		saved, err := loadSettings(w.config)
		if err != nil || saved.Theme != stored || w.prefs.Theme != stored {
			t.Fatalf("expected %s in preferences and on disk, got %s and %s (%v)", stored, w.prefs.Theme, saved.Theme, err)
		}
		if w.draft.text() != draft || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("unexpected Chat change or dispatch", w.notice)
		}
	}
	open := func() {
		t.Helper()
		keyboard(w, tcell.KeyEnter)
		if w.menu != "Preview theme" {
			t.Fatal("expected local theme picker", w.menu, w.notice)
		}
		rows := w.options()
		if w.choice < 0 || w.choice >= len(rows) || strings.TrimSpace(rows[w.choice].label) != "Cobalt" {
			t.Fatal("expected Cobalt selected")
		}
		check("cobalt", "ferro", request)
	}
	check("ferro", "ferro", request)
	open()
	keyboard(w, tcell.KeyDown)
	check("cobalt-light", "ferro", request)
	keyboard(w, tcell.KeyEsc)
	if w.menu != "" {
		t.Fatal("cancel left picker open")
	}
	check("ferro", "ferro", request)
	open()
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" {
		t.Fatal("apply left picker open")
	}
	check("cobalt", "cobalt", "")
}
