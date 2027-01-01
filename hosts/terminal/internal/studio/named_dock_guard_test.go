package studio

import (
	"reflect"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestNamedDockTargetGuards(t *testing.T) {
	const request = "Move Chat to the right of Output"
	for _, mode := range []string{"missing", "duplicate", "changed before placement"} {
		t.Run(mode, func(t *testing.T) {
			p := newPointerTest(t, "Chat")
			w := p.workspace
			scriptedChat(t, w, "unexpected dispatch", false)
			w.layout = node{Pane: "chat"}
			w.layout.divide("row", "output")
			w.focus = 0
			switch mode {
			case "missing":
				w.layout.B.Pane = "tools"
			case "duplicate":
				w.layout.B.divide("column", "output")
			}
			p.screen.SetSize(160, 52)
			p.paint(p.screen)
			if len(w.frame.panes) != len(w.layout.leaves()) {
				t.Fatal("fixture must show every pane")
			}
			w.draft.set(request)
			w.attachment = "private notes"
			before := w.layout.clone()
			if !w.localDashboardRequest(request) {
				t.Error("named dock request could escape local routing")
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "changed before placement" {
				if d := w.pointer.dock; d == nil || d.blocked != "" || d.to != 1 || !reflect.DeepEqual(w.layout, before) {
					t.Fatal("missing uncommitted Output preview", w.notice)
				}
				// The same leaf and index can now refer to a different target.
				w.layout.B.Pane = "tools"
				before = w.layout.clone()
				keyboard(w, tcell.KeyEnter)
			}
			if w.pointer.dock != nil || w.notice == "" || !reflect.DeepEqual(w.layout, before) || w.focus != 0 || w.lastChatMove != nil {
				t.Fatal("invalid target changed layout or left a preview", w.notice)
			}
			if w.draft.text() != request || w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || w.menu != "" {
				t.Fatal("invalid move dispatched work or changed Chat", w.notice)
			}
		})
	}
}
