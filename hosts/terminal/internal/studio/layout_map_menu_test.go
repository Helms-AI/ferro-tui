package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestPreviewSavedLayout(t *testing.T) {
	for _, picker := range []bool{true, false} {
		w := fixture(t)
		w.prefs.Layouts["Morning Review"] = node{Split: "row", Ratio: 50, A: &node{Pane: "chat"}, B: &node{Pane: "agent", Agent: "claude", state: &paneState{text: "private reply"}}}
		w.attachment = "private attachment"
		before := w.name
		request := "Preview layout Morning Review"
		if picker {
			request = "Show my layouts"
		}
		w.draft.set(request)
		w.submit()
		if picker {
			typeText(w, "morning")
			keyboard(w, tcell.KeyTab)
		}
		if w.menu != "Layout preview" || w.confirm != nil || w.name != before || !picker && !w.localDashboardRequest(request) {
			t.Fatal("not a local preview", w.menu, w.notice)
		}
		screen := composerScreen(t, 40, 14)
		draw := func() string { w.paint(screen); return screenText(screen) }
		if first := draw(); !strings.Contains(first, "1 / 2") || !strings.Contains(first, "Chat") || strings.Contains(first, "private") {
			t.Fatal(first)
		}
		keyboard(w, tcell.KeyTab)
		if second := draw(); !strings.Contains(second, "2 / 2") || !strings.Contains(second, "Claude Code") || strings.Contains(second, "private") {
			t.Fatal(second)
		}
		keyboard(w, tcell.KeyBacktab)
		screen.SetSize(120, 32)
		if strings.Contains(draw(), "Claude Code") {
			t.Fatal("map wider than live split")
		}
		screen.SetSize(121, 32)
		if wide := draw(); !strings.Contains(wide, "1 / 2") || !strings.Contains(wide, "Claude Code") || !strings.Contains(wide, "Morning Review") {
			t.Fatal(wide)
		}
		keyboard(w, tcell.KeyEnter)
		if w.confirm != nil || w.name != before || w.menu != "Layout preview" {
			t.Fatal("activated preview")
		}
		keyboard(w, tcell.KeyEscape)
		if picker {
			if w.menu != savedLayoutsMenu || w.query.text() != "morning" {
				t.Fatal("lost search", w.menu, w.query.text())
			}
			keyboard(w, tcell.KeyEscape)
		}
		if w.draft.text() != request || w.attachment != "private attachment" || w.menu != "" || w.name != before {
			t.Fatal("changed workspace")
		}
	}
}
