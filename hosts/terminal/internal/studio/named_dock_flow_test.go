package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMoveChatBelowNamedStatus(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = nil
	w.layout = node{Pane: "chat"}
	w.layout.divide("row", "tools")
	w.layout.B.divide("row", "status")
	w.layout.Ratio, w.layout.B.Ratio = 38, 42
	w.focus = 0
	p.screen.SetSize(200, 54)
	p.paint(p.screen)
	if len(w.frame.panes) != 3 {
		t.Fatal("expected three visible panes")
	}
	chat, tools, status := w.layout.A.local(), w.layout.B.A.local(), w.layout.B.B.local()
	before := w.layout.dockingTree()
	const request = "Move Chat below Status"
	w.draft.set(request)
	w.attachment = "private notes"
	checkLocal := func() {
		t.Helper()
		if w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.chat.queue) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("move changed private context or dispatched work", w.notice)
		}
	}
	checkOriginal := func() {
		t.Helper()
		checkLocal()
		if w.focus != 0 || !reflect.DeepEqual(w.layout, before) || w.layout.A.state != chat || w.layout.B.A.state != tools || w.layout.B.B.state != status {
			t.Fatal("original geometry, focus or private pane states lost", w.notice)
		}
	}
	preview := func() {
		t.Helper()
		keyboard(w, tcell.KeyEnter)
		d := w.pointer.dock
		if d == nil || d.from != 0 || d.to != 2 || d.side != "below" || d.blocked != "" || !w.localDashboardRequest(request) {
			t.Fatal("expected local preview targeting third pane", d, w.notice)
		}
		p.paint(p.screen)
		if !strings.Contains(screenText(p.screen), "Enter Place") {
			t.Fatal("missing placement confirmation hint")
		}
		checkOriginal()
	}
	preview()
	keyboard(w, tcell.KeyEscape)
	if w.pointer.dock != nil || w.draft.text() != request {
		t.Fatal("cancel lost move request")
	}
	checkOriginal()
	preview()
	keyboard(w, tcell.KeyEnter)
	checkLocal()
	if w.pointer.dock != nil || w.draft.text() != "" || w.focus != 2 || w.layout.Split != "row" || w.layout.A.state != tools || w.layout.B.Split != "column" || w.layout.B.A.state != status || w.layout.B.B.state != chat || w.active().Pane != "chat" {
		t.Fatal("Chat was not placed below Status", w.notice)
	}
	p.paint(p.screen)
	typeText(w, "Undo the last Chat move")
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "" {
		t.Fatal("undo request was not consumed", w.notice)
	}
	checkOriginal()
}
