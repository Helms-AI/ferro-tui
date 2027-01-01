package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatStackGuards(t *testing.T) {
	const cmd = "Move Chat to the right and put diagnostics underneath it"
	for _, change := range []string{"draft", "placement", "resize", "other"} {
		p := newPointerTest(t, "Chat")
		w := p.workspace
		w.layout = node{Pane: "chat"}
		w.layout.divide("row", "status")
		w.focus = 0
		p.screen.SetSize(160, 44)
		p.paint(p.screen)
		w.draft.set(cmd)
		keyboard(w, tcell.KeyEnter)
		if w.pointer.dock == nil || !w.localDashboardRequest(cmd) {
			t.Fatal("missing stack preview", w.notice)
		}
		p.paint(p.screen)
		if !strings.Contains(screenText(p.screen), "Output") || !strings.Contains(screenText(p.screen), "Enter Place") {
			t.Fatal("missing output placement review", screenText(p.screen))
		}
		switch change {
		case "draft":
			w.draft.set("New draft")
		case "placement":
			w.layout.B.Pane = "tools"
		case "resize":
			p.screen.SetSize(62, 14)
			p.paint(p.screen)
		case "other":
			w.prefs.Panes = map[string]paneBinding{"output": {Disabled: true}}
		}
		keyboard(w, tcell.KeyEnter)
		if len(w.layout.leaves()) != 2 || w.draft.text() == "" || w.lastChatMove != nil || w.busy != "" {
			t.Errorf("stale move accepted %s", change)
		}
	}
}
