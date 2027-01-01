package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestCancelRepairFromReview(t *testing.T) {
	w, _, _ := draftRepairFixture(t, false)
	t.Cleanup(w.mods.builder.stop)
	screen := composerScreen(t, 40, 14)
	w.stageNewMod("Reports", "Desk")
	w.paint(screen)
	if text := screenText(screen); !strings.Contains(text, "^R Repair links") {
		t.Fatal(text)
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyDown)
	scroll := w.scroll
	keyboard(w, tcell.KeyCtrlR)
	if w.menu != builderMenu || w.mods.builder.repairs == nil {
		t.Fatal("picker unavailable")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != wizardMenu || w.scroll != scroll || !w.mods.wizard.showJSON || w.mods.builder.history.Revision() != 1 || w.mods.wizard.manifest().View[1].Value != "workflow:lost" {
		t.Fatal("review changed on cancel")
	}
	keyboard(w, tcell.KeyCtrlR)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	if w.menu != wizardMenu || !w.mods.wizard.showJSON || w.scroll != 0 || w.mods.wizard.manifest().View[1].Value != "workflow:brief" {
		t.Fatal(screenText(screen))
	}
	keyboard(w, tcell.KeyTab)
	w.paint(screen)
	if strings.Contains(screenText(screen), "^R Repair links") {
		t.Fatal(screenText(screen))
	}
}
