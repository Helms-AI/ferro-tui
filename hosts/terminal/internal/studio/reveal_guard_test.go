package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRevealBindingGuard(t *testing.T) {
	for _, state := range []string{"stale file", "disabled", "unbound", "absent"} {
		t.Run(state, func(t *testing.T) {
			w, e, s := statusInputFixture(t)
			t.Cleanup(w.mods.stop)
			w.layout = node{Pane: "chat"}
			if state != "absent" {
				w.layout.divide("row", "status")
			}
			switch state {
			case "disabled":
				w.prefs.Panes["status"] = paneBinding{Disabled: true}
			case "unbound":
				delete(w.prefs.Panes, "status")
			}
			s.SetSize(120, 32)
			w.paint(s)
			w.returnToPaneBindings("status")
			w.paint(s)
			if w.options()[w.choice].label != "Status" {
				t.Fatal("missing Status row")
			}
			if state == "stale file" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			binding := w.prefs.Panes["status"]
			before := w.layout.leaves()
			choice := w.choice
			w.notice = ""
			keyboard(w, tcell.KeyTab)
			if w.menu != "Pane bindings" || w.choice != choice || w.focus != 0 || w.active().Pane != "chat" || w.confirm != nil || w.prefs.Panes["status"] != binding {
				t.Fatal("unavailable reveal changed focus, binding or menu", w.menu, w.notice)
			}
			after := w.layout.leaves()
			if len(after) != len(before) || after[0] != before[0] || len(before) > 1 && (after[1] != before[1] || after[1].Pane != "status") {
				t.Fatal("reveal replaced current layout")
			}
			if w.draft.text() != "unsent" || w.attachment != "private" || len(w.history) != 0 || w.busy != "" || len(w.runs.latest) != 0 {
				t.Fatal("lost Chat context or started work")
			}
			if w.notice == "" || strings.Contains(w.notice, e.Path) || strings.Contains(w.notice, "private") {
				t.Fatalf("expected local recovery guidance, got %q", w.notice)
			}
		})
	}
}
