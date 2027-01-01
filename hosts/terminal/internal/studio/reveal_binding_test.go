package studio

import (
	"os"
	"slices"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRevealBindingStatus(t *testing.T) {
	w, e, screen := statusInputFixture(t)
	t.Cleanup(w.mods.stop)
	typeText(w, "Ada")
	form := w.paintedStatusForm(w.active(), e)
	w.layout.divide("column", "chat")
	w.layout.Ratio = 63
	w.focus, w.zoom = 1, true
	w.priorLayout = w.saveLayout()
	w.lastChatMove = &chatMove{}
	prior, move := w.priorLayout, w.lastChatMove
	before := w.layout.leaves()
	w.returnToPaneBindings("status")
	if got := w.revealTarget(); got != "status" {
		t.Fatal("missing existing Status target", got)
	}
	keyboard(w, tcell.KeyTab)
	if w.menu != "" || w.zoom || w.focus != 0 || w.layout.Ratio != 63 || !slices.Equal(w.layout.leaves(), before) || w.priorLayout != prior || w.lastChatMove != move {
		t.Fatal("reveal changed layout or undo state, or did not return to Status", w.menu, w.focus, w.notice)
	}
	w.paint(screen)
	if got := w.paintedStatusForm(w.active(), e); got == nil || got != form || got.fields["who"].text() != "Ada" || w.draft.text() != "unsent" || w.attachment != "private" {
		t.Fatal("lost form or chat input")
	}
}

func TestRevealBindingDashboard(t *testing.T) {
	w, _ := editDashboardFixture(t, "tools")
	w.layout.divide("column", "chat")
	w.layout.B.divide("row", "tools")
	for _, tc := range []struct{ focus, want int }{{2, 2}, {1, 0}} {
		w.focus, w.zoom = tc.focus, true
		w.returnToPaneBindings("tools")
		if w.revealTarget() != "tools" {
			t.Fatal("missing dashboard target")
		}
		keyboard(w, tcell.KeyTab)
		if w.focus != tc.want || w.zoom || w.menu != "" {
			t.Fatal("wrong duplicate pane", w.focus, w.menu)
		}
	}
}

func TestRevealBindingGuards(t *testing.T) {
	for _, mode := range []string{"absent", "other menu", "negative", "past end", "built-in", "disabled", "missing", "ambiguous", "on disk"} {
		t.Run(mode, func(t *testing.T) {
			w, e := statusBindingFixture(t)
			w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
			w.layout.divide("row", "chat")
			w.focus, w.zoom = 1, true
			w.returnToPaneBindings("status")
			want := ""
			switch mode {
			case "absent":
				w.layout.A.Pane = "output"
			case "other menu":
				w.menu = "Settings"
			case "negative":
				w.choice = -1
			case "past end":
				w.choice = len(builtins)
			case "built-in":
				delete(w.prefs.Panes, "status")
			case "disabled":
				w.prefs.Panes["status"] = paneBinding{Disabled: true}
			case "missing":
				w.mods.entries = nil
			case "ambiguous":
				w.mods.entries = append(w.mods.entries, e)
			case "on disk":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
				want = "status"
			}
			menu, choice, leaves := w.menu, w.choice, w.layout.leaves()
			if got := w.revealTarget(); got != want {
				t.Fatalf("catalog lookup got %q want %q", got, want)
			}
			w.revealBinding()
			if w.menu != menu || w.choice != choice || w.focus != 1 || !w.zoom || !slices.Equal(leaves, w.layout.leaves()) {
				t.Fatal("invalid reveal changed workspace")
			}
			if mode == "on disk" && w.notice == "" {
				t.Fatal("no stale file guidance")
			}
		})
	}
}
