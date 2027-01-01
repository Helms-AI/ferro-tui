package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestOriginalDashboardLabel(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "mod")
	screen := composerScreen(t, 110, 30)
	w.paint(screen)
	typeText(w, "/")
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Original · Build status") {
		t.Fatal("unchanged dashboard presented as a new draft")
	}
	typeText(w, "Add the last test result")
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Draft 2 · Build status") {
		t.Fatal("changed preview missing draft label")
	}
}

func TestUnsentDashboardInstructionNeedsConfirmation(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "mod")
	w.paint(composerScreen(t, 100, 26))
	typeText(w, "/Please add")
	keyboard(w, tcell.KeyEscape)
	if w.mods.builder.stage != builderDiscard || w.menu != builderMenu {
		t.Fatal("lost unsent instruction")
	}
	keyboard(w, tcell.KeyEscape)
	if w.mods.builder.instruction.text() != "Please add" {
		t.Fatal("draft lost")
	}
}
