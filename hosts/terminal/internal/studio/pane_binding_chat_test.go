package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestOpenStatusChoicesByIdentity(t *testing.T) {
	w, e := statusBindingFixture(t)
	other := e
	other.ID, other.Path = "another", "elsewhere"
	w.mods.entries = []mod.Entry{other, e}
	w.draft.set("unsent")
	w.attachment = "private"
	if !w.openStatusChoices(e.ID, e.Path) || w.menu != "Bind Status" || w.choice != 3 || len(w.options()) != 4 || w.options()[w.choice].label != e.Name {
		t.Fatal("expected second same-name form highlighted", w.menu, w.choice)
	}
	if w.binding(w.active()).active() || w.draft.text() != "unsent" || w.attachment != "private" {
		t.Fatal("opening changed binding or draft")
	}
	keyboard(w, tcell.KeyEnter)
	if w.binding(w.active()) != (paneBinding{Form: e.ID, Path: e.Path}) {
		t.Fatal("wrong selection")
	}
	if !w.openStatusChoices("", "") || w.choice != 0 || w.options()[0].label != "Built-in" || !w.binding(w.active()).active() {
		t.Fatal("expected staged restoration")
	}
	keyboard(w, tcell.KeyEscape)
	if !w.binding(w.active()).active() {
		t.Fatal("Esc applied restoration")
	}
	if !w.openStatusChoices("", "") {
		t.Fatal("missing Built-in")
	}
	keyboard(w, tcell.KeyEnter)
	if w.binding(w.active()).active() {
		t.Fatal("failed to restore via picker")
	}
}

func TestOpenStatusChoicesRejectsMissingForm(t *testing.T) {
	w, e := statusBindingFixture(t)
	manageOption(t, w, "Status")
	keyboard(w, tcell.KeyDown)
	w.query.set("original")
	rows := w.mods.statusChoices
	for _, tc := range []struct{ id, path string }{{"missing", e.Path}, {e.ID, "elsewhere"}, {"", e.Path}, {e.ID, ""}} {
		if w.openStatusChoices(tc.id, tc.path) || w.menu != "Bind Status" || w.choice != 1 || w.query.text() != "original" || &w.mods.statusChoices[0] != &rows[0] {
			t.Fatal("failed lookup disturbed existing picker")
		}
	}
	w.mods.entries[0].SchemaVersion = 2
	if w.openStatusChoices(e.ID, e.Path) {
		t.Fatal("dashboard substituted for requested form")
	}
}

func TestOpenStatusChoicesStaleSelection(t *testing.T) {
	w, e := statusBindingFixture(t)
	if !w.openStatusChoices(e.ID, e.Path) {
		t.Fatal("no selection")
	}
	w.mods.entries[0].Digest = "changed"
	w.notice = ""
	keyboard(w, tcell.KeyEnter)
	if w.notice == "" || w.menu != "Bind Status" || w.binding(w.active()).active() {
		t.Fatal("stale form selection applied")
	}
}
