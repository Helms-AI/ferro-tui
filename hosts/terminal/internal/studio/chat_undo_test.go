package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatUndoLastMove(t *testing.T) {
	for _, scenario := range []string{"live form", "resize", "reopen"} {
		t.Run(scenario, func(t *testing.T) {
			w, _, screen := statusInputFixture(t)
			t.Cleanup(w.mods.stop)
			scriptedChat(t, w, "Unexpected provider request", false)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.name = "Chat"
			w.layout = node{Pane: "chat"}
			w.layout.divide("row", "status")
			w.layout.Ratio = 68
			w.focus = 0
			screen.SetSize(160, 42)
			w.paint(screen)
			w.draft.set("Move Chat to the right")
			keyboard(w, tcell.KeyEnter)
			if w.pointer.dock == nil {
				t.Fatal("missing move preview", w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			w.paint(screen)
			if w.layout.Ratio != 32 || w.layout.B.Pane != "chat" || w.focus != 1 || w.draft.text() != "" {
				t.Fatal("placement failed", w.notice)
			}
			switch scenario {
			case "live form":
				keyboard(w, tcell.KeyTab)
				typeText(w, "after move")
				keyboard(w, tcell.KeyEnter)
				keyboard(w, tcell.KeyTab)
			case "resize":
				w.key(tcell.NewEventKey(tcell.KeyRune, '+', tcell.ModAlt))
				if w.layout.Ratio != 37 {
					t.Fatal("resize failed")
				}
			case "reopen":
				old := w.layout.A
				keyboard(w, tcell.KeyF3)
				keyboard(w, tcell.KeyF2)
				if w.layout.A == old || w.layout.Ratio != 32 || w.layout.B.Pane != "chat" {
					t.Fatal("expected independent reopened layout")
				}
				keyboard(w, tcell.KeyTab)
			}
			if w.active().Pane != "chat" {
				t.Fatal("lost chat focus")
			}
			const request = "Undo the last Chat move"
			undo := func() {
				t.Helper()
				typeText(w, request)
				keyboard(w, tcell.KeyEnter)
				if len(w.history) != 0 || w.busy != "" || w.attachment != "private" || len(w.chat.queue) != 0 {
					t.Fatal("undo left local Chat or consumed attachment", w.notice)
				}
			}
			if scenario == "live form" {
				f := w.paintedStatusForm(w.layout.A, w.boundForm(w.layout.A))
				if f == nil || f.fields["who"].text() != "after move" || f.result == "" {
					t.Fatal("missing live form before undo", w.notice)
				}
				undo()
				if w.draft.text() != "" || w.focus != 0 || w.layout.A.Pane != "chat" || w.layout.Ratio != 68 || w.layout.B.Pane != "status" {
					t.Fatal("did not restore original layout", w.notice)
				}
				if w.paintedStatusForm(w.layout.B, w.boundForm(w.layout.B)) != f || f.fields["who"].text() != "after move" || f.result == "" {
					t.Fatal("undo reverted live form")
				}
			}
			first, second, ratio, focus := w.layout.A, w.layout.B, w.layout.Ratio, w.focus
			undo()
			if w.draft.text() != request || w.layout.A != first || w.layout.B != second || w.layout.Ratio != ratio || w.focus != focus || w.notice == "" {
				t.Fatal("unavailable undo changed workspace or lost request", w.notice)
			}
		})
	}
}
