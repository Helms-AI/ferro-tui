package studio

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
)

func TestEditorDiagnosticJumpAndReload(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Greeting", menu: "Tools"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	s := composerScreen(t, 40, 14)
	w.editMod(e)
	const name = "界 Café"
	valid := strings.Replace(strings.ReplaceAll(e.Source, "\n", "\r\n"), "Greeting", name, 1)
	before, after, ok := strings.Cut(valid, name+"\"")
	if !ok {
		t.Fatal("missing name in template")
	}
	before += name + "\""
	d := w.mods.edit
	d.buffer.set(valid)
	d.buffer.pos = utf8.RuneCountInString(before)
	typeText(w, "?")
	bad := before + "?" + after
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != modEditor || d.buffer.text() != bad || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("failed save must retain malformed draft and original file", w.notice)
	}
	line := fmt.Sprintf("Line %d", strings.Count(before, "\n")+1)
	w.notice = "Reloaded"
	keyboard(w, tcell.KeyCtrlE)
	w.paint(s)
	if got := screenText(s); !strings.Contains(got, line) || !strings.Contains(got, "Ctrl+G") {
		t.Errorf("missing persistent jump hint %s after navigation: %s", line, got)
	}
	keyboard(w, tcell.KeyCtrlG)
	w.paint(s)
	if d.buffer.pos != utf8.RuneCountInString(before) || !strings.Contains(screenText(s), "?") {
		t.Fatalf("expected cursor on bad character at rune %d, got %d: %s", utf8.RuneCountInString(before), d.buffer.pos, screenText(s))
	}
	keyboard(w, tcell.KeyDelete)
	w.paint(s)
	if d.buffer.text() != valid || strings.Contains(screenText(s), line) {
		t.Fatal("correction should clear the diagnostic", screenText(s))
	}
	keyboard(w, tcell.KeyCtrlS)
	finishModScan(t, w)
	if saved := w.modNamed(e.ID); w.mods.edit != nil || saved == nil || saved.Name != name || saved.Source != valid || w.active().Mod != e.ID {
		t.Fatal("corrected manifest did not reload", w.notice)
	}
}

func TestEditorDiagnosticUnexpectedEOF(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Greeting", menu: "Tools"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.editMod(e)
	const incomplete = "{\r\n  \"name\": \"界\"\r\n  "
	w.mods.edit.buffer.set(incomplete)
	keyboard(w, tcell.KeyCtrlS)
	w.notice = ""
	keyboard(w, tcell.KeyCtrlA)
	keyboard(w, tcell.KeyCtrlG)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if w.mods.edit.buffer.pos != utf8.RuneCountInString(incomplete) || !strings.Contains(screenText(s), "Line 3") || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("expected jump to missing end of document", screenText(s))
	}
}

func TestEditorDiagnosticPrivateField(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Greeting", menu: "Tools"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.editMod(e)
	const secret = "privateFieldFromInput"
	bad := strings.Replace(e.Source, "{", "{\""+secret+"\":1,", 1)
	w.mods.edit.buffer.set(bad)
	keyboard(w, tcell.KeyCtrlS)
	if w.notice == "" || strings.Contains(w.notice, secret) || w.mods.edit.buffer.text() != bad || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("invalid field must stay in the editor without echoing its name in the diagnostic")
	}
}
