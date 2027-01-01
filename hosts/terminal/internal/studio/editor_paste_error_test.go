package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestEditorPasteInvalidatesJump(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Greeting", menu: "Tools"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	screen := composerScreen(t, 40, 14)
	w.editMod(e)
	typeText(w, "?")
	keyboard(w, tcell.KeyCtrlS)
	keyboard(w, tcell.KeyEnd)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Ctrl+G") {
		t.Fatal("missing persistent jump hint", screenText(screen), w.mods.edit.issue)
	}
	w.pasting = true
	typeText(w, " ")
	w.pasting = false
	pos := w.mods.edit.buffer.pos
	keyboard(w, tcell.KeyCtrlG)
	w.paint(screen)
	if strings.Contains(screenText(screen), "Ctrl+G") || pos != w.mods.edit.buffer.pos {
		t.Fatal("paste retained a stale diagnostic")
	}
}
