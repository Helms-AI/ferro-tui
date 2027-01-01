package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatDockReview(t *testing.T) {
	for _, dir := range []string{"right", "bottom"} {
		p := newPointerTest(t, "Chat")
		w := p.workspace
		scriptedChat(t, w, "unexpected reply", false)
		w.layout = node{Pane: "chat"}
		w.layout.divide("row", "status")
		w.focus = 0
		p.screen.SetSize(140, 42)
		p.paint(p.screen)
		text := "Move Chat to the " + dir
		w.draft.set(text)
		w.attachment = "private"
		keyboard(w, tcell.KeyEnter)
		if w.pointer.dock == nil || w.layout.A.Pane != "chat" || len(w.history) != 0 || w.busy != "" {
			t.Fatal("missing local preview", w.notice)
		}
		p.paint(p.screen)
		if !strings.Contains(screenText(p.screen), "Enter Place") {
			t.Fatal("missing placement hint")
		}
		keyboard(w, tcell.KeyEscape)
		if w.draft.text() != text || w.layout.A.Pane != "chat" {
			t.Fatal("cancel lost input")
		}
		keyboard(w, tcell.KeyEnter)
		keyboard(w, tcell.KeyEnter)
		if w.layout.B.Pane != "chat" || w.active().Pane != "chat" || w.attachment != "private" || w.draft.text() != "" || (w.layout.Split == "column") != (dir == "bottom") {
			t.Fatal("move not applied", w.notice)
		}
	}
}

func TestChatDockWithoutVisibleTarget(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.layout = node{Pane: "chat"}
	p.paint(p.screen)
	w.draft.set("Move Chat to the left")
	w.submit()
	if w.pointer.dock != nil || !strings.Contains(w.notice, "pane") || w.draft.text() == "" {
		t.Fatal("single pane move lost request", w.notice)
	}
}
