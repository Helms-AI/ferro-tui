package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChooseStatusFromChat(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Team greeting", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private notes"
	text := "Use form Team greeting in Status"
	w.draft.set(text)
	w.submit()
	if w.menu != "Bind Status" || w.choice >= len(w.options()) || w.options()[w.choice].label != e.Name || w.prefs.Panes["status"].active() {
		t.Fatal("no staged selection", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != text || w.attachment != "private notes" || w.prefs.Panes["status"].active() {
		t.Fatal("cancel discarded work")
	}
	w.submit()
	keyboard(w, tcell.KeyEnter)
	if w.prefs.Panes["status"].Form != e.ID {
		t.Fatal(w.notice)
	}
	w.menuAt("")
	w.draft.set("Restore built-in Status")
	w.submit()
	if w.menu != "Bind Status" || w.choice != 0 || w.prefs.Panes["status"].Form != e.ID {
		t.Fatal("restore skipped review")
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "clears form input") {
		t.Fatal(screenText(s))
	}
	keyboard(w, tcell.KeyEnter)
	if w.prefs.Panes["status"].active() || w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" {
		t.Fatal("unexpected side effects")
	}
}

func TestUnknownStatusFormStaysLocal(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Team actions", menu: "Mods", kind: 1}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	for _, name := range []string{"Missing", e.ID, e.Name} {
		text := "Use form " + name + " in Status"
		w.draft.set(text)
		if !w.modChat(text) || w.menu != "" || w.notice == "" || w.draft.text() != text || w.prefs.Panes["status"].active() {
			t.Fatal("failed lookup leaked or staged wrong selection", name)
		}
	}
}
