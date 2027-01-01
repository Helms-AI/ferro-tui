package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestDockChatToNamedPane(t *testing.T) {
	for _, tc := range []struct{ target, pane, side string }{
		{"above the Project pane", "files", "above"},
		{"to the left of Tools", "tools", "left"},
		{"below Diagnostics", "output", "below"},
		{"underneath Output", "output", "below"},
		{"to the right of the Status pane", "status", "right"},
	} {
		p := newPointerTest(t, "Chat")
		w := p.workspace
		w.layout = node{Pane: "chat"}
		w.layout.divide("row", "review")
		w.layout.B.divide("column", tc.pane)
		w.focus = 0
		p.screen.SetSize(190, 52)
		p.paint(p.screen)
		request := "Please move Chat " + tc.target + "."
		w.draft.set(request)
		keyboard(w, tcell.KeyEnter)
		d := w.pointer.dock
		if d == nil || d.to != 2 || d.side != tc.side || d.blocked != "" || !w.localDashboardRequest(request) {
			t.Errorf("missing explicit target %s: %s", request, w.notice)
			continue
		}
		p.paint(p.screen)
		if strings.Contains(screenText(p.screen), "Tab Target") {
			t.Error("named target should stay fixed")
		}
		keyboard(w, tcell.KeyTab)
		if w.pointer.dock != d || d.to != 2 {
			t.Error("key changed named target")
		}
		keyboard(w, tcell.KeyEscape)
	}
}
