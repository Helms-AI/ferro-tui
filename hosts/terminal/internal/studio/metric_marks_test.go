package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMetricMarkVisibility(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.draft.set(dashboardCommand)
	w.submit()
	typeText(w, "mods.paused")
	p.screen.SetSize(40, 14)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "^T Mark") {
		t.Fatal("mark hint missing", screenText(p.screen))
	}
	keyboard(w, tcell.KeyCtrlT)
	p.paint(p.screen)
	if rows := w.options(); len(rows) != 2 || rows[0].label != "✓ Paused Mods" || rows[1].label != "Link · Paused Mods" || !strings.Contains(screenText(p.screen), "1 marked") {
		t.Fatal("expected only the public metric marked", screenText(p.screen))
	}
	keyboard(w, tcell.KeyCtrlT)
	p.paint(p.screen)
	if strings.Contains(screenText(p.screen), "1 marked") || w.options()[0].label != "Paused Mods" {
		t.Fatal("toggle did not clear mark")
	}
}

func TestMetricMarksDraftAfterEmptySearch(t *testing.T) {
	w := fixture(t)
	w.draft.set(dashboardCommand)
	w.submit()
	typeText(w, "git.branch")
	keyboard(w, tcell.KeyCtrlT)
	typeText(w, "zzz")
	if len(w.options()) != 0 {
		t.Fatal("expected no visible match")
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || w.draft.text() != "Build a dashboard showing the git.branch metric." {
		t.Fatal("marked selection lost", w.menu, w.draft.text())
	}
}
