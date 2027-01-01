package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatStackPlacementFromChat(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = nil
	w.layout = node{Pane: "chat"}
	w.layout.divide("row", "status")
	w.layout.Ratio = 58
	w.focus = 0
	p.screen.SetSize(160, 44)
	p.paint(p.screen)
	if len(w.frame.panes) != 2 {
		t.Fatal("expected Chat and Status only")
	}
	chat, status := w.layout.A.local(), w.layout.B.local()
	before := w.layout.dockingTree()
	const request = "Move Chat to the right and put diagnostics underneath it"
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
		if w.focus != 0 || !reflect.DeepEqual(w.layout, before) || w.layout.A.state != chat || w.layout.B.state != status {
			t.Fatal("original geometry, focus or private pane states lost", w.notice)
		}
	}
	preview := func() {
		t.Helper()
		keyboard(w, tcell.KeyEnter)
		d := w.pointer.dock
		if d == nil || d.blocked != "" || !w.localDashboardRequest(request) {
			t.Fatal("expected local placement preview for Chat and diagnostics", d, w.notice)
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
	if w.pointer.dock != nil || w.draft.text() != "" || w.focus != 1 || w.layout.Split != "row" || w.layout.A.Pane != "status" || w.layout.A.state != status || w.layout.B.Split != "column" || w.layout.B.A.Pane != "chat" || w.layout.B.A.state != chat || w.layout.B.B.Pane != "output" || w.active() != w.layout.B.A {
		t.Fatal("expected Status on the left, focused Chat above Output on the right", w.notice)
	}
	p.paint(p.screen)
	if len(w.frame.panes) != 3 {
		t.Fatal("all three panes should fit after placement")
	}
	typeText(w, "Undo the last Chat move")
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "" {
		t.Fatal("undo request was not consumed", w.notice)
	}
	checkOriginal()
}
