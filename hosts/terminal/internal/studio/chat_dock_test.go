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

func TestChatMoveKeepsPaneShare(t *testing.T) {
	for _, tc := range []struct {
		axis, side string
		from       int
	}{
		{"row", "right", 0}, {"row", "left", 1}, {"column", "bottom", 0}, {"column", "top", 1},
	} {
		t.Run(tc.side, func(t *testing.T) {
			p := newPointerTest(t, "Chat")
			w := p.workspace
			w.layout = node{Pane: "chat"}
			w.layout.divide(tc.axis, "status")
			if tc.from == 1 {
				w.layout.A, w.layout.B = w.layout.B, w.layout.A
			}
			w.focus = tc.from
			w.layout.Ratio = 73
			p.screen.SetSize(155, 62)
			p.paint(p.screen)
			w.draft.set("Move Chat to the " + tc.side)
			w.submit()
			if w.pointer.dock == nil {
				t.Fatal("no preview")
			}
			keyboard(w, tcell.KeyEnter)
			if w.layout.Ratio != 27 || w.focus == tc.from || w.active().Pane != "chat" {
				t.Fatal("lost split share", w.layout.Ratio)
			}
		})
	}
}

func TestChatAlreadyOnSide(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.layout = node{Pane: "chat"}
	w.layout.divide("row", "status")
	w.layout.Ratio = 68
	w.focus = 0
	first := w.layout.A
	p.paint(p.screen)
	w.draft.set("Move Chat to the left")
	w.submit()
	keyboard(w, tcell.KeyEnter)
	if w.layout.A != first || w.layout.Ratio != 68 || !strings.Contains(w.notice, "already") || w.draft.text() != "" {
		t.Fatal("unnecessary reposition", w.notice, w.layout.Ratio)
	}
}
