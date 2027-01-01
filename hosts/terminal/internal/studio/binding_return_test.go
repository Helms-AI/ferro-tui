package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestReturnToBoundSlot(t *testing.T) {
	w, _ := statusBindingFixture(t)
	manageOption(t, w, "Review")
	manageOption(t, w, "Disabled")
	if w.menu != "Pane bindings" || w.options()[w.choice].label != "Review" {
		t.Fatal("lost Review", w.menu, w.choice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Bind Review" || w.options()[w.choice].label != "Disabled" {
		t.Fatal("missing current choice", w.menu, w.choice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "Pane bindings" || w.options()[w.choice].label != "Review" {
		t.Fatal("lost pane after cancel")
	}
}

func TestRestoreBindingFromChatStillTargetsBuiltIn(t *testing.T) {
	w, _ := paneChatFixture(t)
	w.prefs.Panes["review"] = paneBinding{Disabled: true}
	w.draft.set("Restore built-in Review")
	w.submit()
	if w.menu != "Bind Review" || w.choice != 0 {
		t.Fatal("restore changed", w.menu)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.draft.text() != "Restore built-in Review" || !w.prefs.Panes["review"].Disabled {
		t.Fatal("lost Chat context")
	}
}

func TestShowBoundPaneFromChat(t *testing.T) {
	for _, label := range []string{"Status", "Review"} {
		w, _ := paneChatFixture(t)
		c, _ := paneByLabel(label)
		w.prefs.Panes[c.ID] = paneBinding{Disabled: true}
		w.draft.set("Show " + label + " pane choices")
		w.submit()
		if w.menu != "Bind "+label || w.choice != 1 {
			t.Fatal("expected current binding", label, w.choice)
		}
	}
}
