package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestBindingFocusStatus(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Team greeting", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	s := composerScreen(t, 40, 14)
	selected := func() option {
		t.Helper()
		rows := w.options()
		if w.choice < 0 || w.choice >= len(rows) {
			t.Fatal("missing selection", w.menu, w.choice)
		}
		return rows[w.choice]
	}
	choose := func(label string) {
		t.Helper()
		for range w.options() {
			if selected().label == label {
				keyboard(w, tcell.KeyEnter)
				return
			}
			keyboard(w, tcell.KeyDown)
		}
		t.Fatal("missing option", label, w.menu)
	}
	checkStatus := func() {
		t.Helper()
		if w.menu != "Pane bindings" {
			t.Errorf("expected return to Pane bindings, got %q", w.menu)
			return
		}
		w.paint(s)
		if row := selected(); row.label != "Status" || row.detail != e.Name {
			t.Errorf("wanted Status with applied form, got %q %q", row.label, row.detail)
		}
		if body := screenText(s); !strings.Contains(body, "Accepts dashboards and forms") || !strings.Contains(body, "1 form") {
			t.Errorf("wrong pane availability: %s", body)
		}
	}
	keyboard(w, tcell.KeyF5)
	choose("Pane bindings")
	choose("Status")
	choose(e.Name)
	applied := w.prefs.Panes["status"]
	if applied.Form != e.ID || applied.Path != e.Path {
		t.Fatal("form was not applied", w.notice)
	}
	checkStatus()
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyF5)
	choose("Pane bindings")
	choose("Status")
	if w.menu != "Bind Status" {
		t.Fatal("failed to reopen Status", w.menu)
	}
	if got := selected().label; got != e.Name {
		t.Errorf("expected applied form highlighted, got %q", got)
	}
	keyboard(w, tcell.KeyUp)
	keyboard(w, tcell.KeyEscape)
	checkStatus()
	if w.prefs.Panes["status"] != applied {
		t.Fatal("cancel changed applied binding")
	}
}
