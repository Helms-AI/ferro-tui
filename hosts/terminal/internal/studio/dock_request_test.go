package studio

import (
	"reflect"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDockRequest(t *testing.T) {
	for _, kind := range []string{"place", "changed", "cancel", "blocked", "ordinary"} {
		t.Run(kind, func(t *testing.T) {
			p := newPointerTest(t, "Project")
			w := p.workspace
			const request = "Swap panes"
			w.draft.set(request)
			w.attachment = "private"
			before := w.layout.clone()
			w.dockFocused("swap")
			d := w.pointer.dock
			if d == nil || d.blocked != "" {
				t.Fatal("missing dock preview")
			}
			d.request = request
			key := tcell.KeyEnter
			want := request
			switch kind {
			case "place":
				want = ""
			case "changed":
				want = request + " "
				w.draft.set(want)
			case "cancel":
				key = tcell.KeyEscape
			case "blocked":
				w.zoom = true
			case "ordinary":
				d.request = ""
			}
			keyboard(w, key)
			if w.draft.text() != want || w.attachment != "private" || w.pointer.dock != nil {
				t.Fatal("incorrect draft or context after preview", w.draft.text())
			}
			if kind == "place" || kind == "ordinary" {
				if w.focus != d.to || w.active().Pane != "files" || reflect.DeepEqual(w.layout, before) {
					t.Fatal("move not applied")
				}
			} else if !reflect.DeepEqual(w.layout, before) || w.focus != d.from {
				t.Fatal("unapproved move applied")
			}
			if kind == "changed" && w.notice == "" {
				t.Fatal("changed request needs feedback")
			}
		})
	}
}
