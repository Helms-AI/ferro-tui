package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestStatusFormLiveDock(t *testing.T) {
	for _, side := range []string{"swap", "right"} {
		t.Run(side, func(t *testing.T) {
			w, e, _ := statusInputFixture(t)
			w.layout.divide("row", "status")
			w.name = "Work"
			s := composerScreen(t, 140, 30)
			w.paint(s)
			for i, value := range []string{"first private", "second private"} {
				w.focus = i
				typeText(w, value)
				keyboard(w, tcell.KeyEnter)
			}
			w.focus = 0
			w.applyDock(&dockIntent{source: w.active(), from: 0, to: 1, side: side})
			w.paint(s)
			if w.focus != 1 {
				t.Fatal("dock failed", w.notice)
			}
			for i, want := range []string{"second private", "first private"} {
				f := w.paintedStatusForm(w.layout.leaves()[i], e)
				if f == nil || f.fields["who"].text() != want || !strings.Contains(f.result, want) {
					t.Fatalf("%s lost live form %d", side, i)
				}
			}
			saved, ok := w.prefs.Layouts["Work"]
			if !ok {
				t.Fatal("missing named layout")
			}
			for _, n := range saved.leaves() {
				if n.state != nil && n.state.statusForm != nil {
					t.Fatal("private inputs retained by named layout")
				}
			}
		})
	}
}

func TestStatusFormFailedLayoutChange(t *testing.T) {
	for _, action := range []string{"split", "open"} {
		t.Run(action, func(t *testing.T) {
			w, e, s := statusInputFixture(t)
			typeText(w, "pending")
			// A legal leaf at maximum depth cannot split again.
			for range 6 {
				previous := w.layout
				w.layout = node{Split: "row", Ratio: 50, A: &previous, B: &node{Pane: "tools"}}
			}
			if err := w.layout.validate(0); err != nil {
				t.Fatal(err)
			}
			if action == "split" {
				w.split("row")
			} else {
				w.openMod(e.ID)
			}
			w.paint(s)
			f := w.paintedStatusForm(w.active(), e)
			if w.notice == "" || w.focus != 0 || len(w.layout.leaves()) != 7 || f == nil || f.fields["who"].text() != "pending" {
				t.Fatalf("%s discarded draft or changed layout, notice %q", action, w.notice)
			}
		})
	}
}

func TestStatusFormOpenModKeepsNamedLayoutPrivate(t *testing.T) {
	w, e, _ := statusInputFixture(t)
	w.name = "Work"
	typeText(w, "private")
	w.openMod(e.ID)
	saved, ok := w.prefs.Layouts["Work"]
	if !ok || saved.Pane != "status" || saved.state != nil && saved.state.statusForm != nil {
		t.Fatal("Mod open leaked draft to named layout")
	}
	if f := w.paintedStatusForm(w.layout.A, e); f == nil || f.fields["who"].text() != "private" {
		t.Fatal("open discarded live form")
	}
}
