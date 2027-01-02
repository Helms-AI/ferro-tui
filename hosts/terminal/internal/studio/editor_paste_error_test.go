package studio

import (
	"os"
	"path/filepath"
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

func TestEditorRegistryErrorDoesNotMoveCaret(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Greeting", menu: "Tools"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.editMod(e)
	if err := os.WriteFile(filepath.Join(w.config, "mods.json"), []byte("{"+strings.Repeat(" ", 4096)+"?"), 0600); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.mods.edit.issue != nil || !strings.Contains(w.notice, "mods.json") {
		t.Fatal("registry problem assigned to manifest", w.notice)
	}
	keyboard(w, tcell.KeyCtrlG)
	if w.mods.edit.buffer.pos != 0 {
		t.Fatal("moved to another file's offset")
	}
}
