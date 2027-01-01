package studio

import (
	"reflect"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatStackExistingOutput(t *testing.T) {
	const request = "Move Chat to the left and put Output below it"
	for _, mode := range []string{"place and undo", "duplicate", "disabled", "too small"} {
		t.Run(mode, func(t *testing.T) {
			p := newPointerTest(t, "Chat")
			w := p.workspace
			scriptedChat(t, w, "unexpected dispatch", false)
			w.layout = node{Pane: "tools"}
			w.layout.divide("row", "output")
			w.layout.B.divide("row", "chat")
			w.layout.Ratio, w.layout.B.Ratio = 34, 42
			w.focus = 2
			p.screen.SetSize(210, 54)
			switch mode {
			case "duplicate":
				w.layout.A.Pane = "output"
			case "disabled":
				w.prefs.Panes = map[string]paneBinding{"output": {Disabled: true}}
			case "too small":
				p.screen.SetSize(40, 14)
			}
			p.paint(p.screen)
			if mode != "too small" && len(w.frame.panes) != 3 {
				t.Fatal("expected three visible panes")
			}
			tools, output, chat := w.layout.A.local(), w.layout.B.A.local(), w.layout.B.B.local()
			before := w.layout.dockingTree()
			w.attachment = "private notes"
			w.draft.set(request)
			checkLocal := func() {
				t.Helper()
				if w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.chat.queue) != 0 || len(w.runs.latest) != 0 {
					t.Fatal("stack request dispatched work or changed context", w.notice)
				}
			}
			checkOriginal := func() {
				t.Helper()
				checkLocal()
				if w.focus != 2 || !reflect.DeepEqual(w.layout, before) || w.layout.A.state != tools || w.layout.B.A.state != output || w.layout.B.B.state != chat {
					t.Fatal("lost pane identity, order or geometry", w.notice)
				}
			}
			if !w.localDashboardRequest(request) {
				t.Error("stack request could escape local routing")
			}
			keyboard(w, tcell.KeyEnter)
			checkOriginal()
			if w.draft.text() != request {
				t.Fatal("lost request before placement")
			}
			if mode != "place and undo" {
				if w.pointer.dock != nil || w.lastChatMove != nil || w.notice == "" {
					t.Fatal("unavailable stack offered placement", w.notice)
				}
				return
			}
			if d := w.pointer.dock; d == nil || d.blocked != "" {
				t.Fatal("expected placement preview", w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			checkLocal()
			if w.pointer.dock != nil || w.draft.text() != "" || len(w.layout.leaves()) != 3 || w.layout.Split != "row" || w.layout.A.Split != "column" || w.layout.A.A.state != chat || w.layout.A.B.state != output || w.layout.B.state != tools || w.active().Pane != "chat" {
				t.Fatal("expected Chat above existing Output with Tools on the right", w.notice)
			}
			p.paint(p.screen)
			typeText(w, "Undo the last Chat move")
			keyboard(w, tcell.KeyEnter)
			if w.draft.text() != "" || w.lastChatMove != nil {
				t.Fatal("undo not consumed", w.notice)
			}
			checkOriginal()
		})
	}
}
