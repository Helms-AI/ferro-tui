package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFormPreviewPasteLimit(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m := previewExample()
	m.ID, m.Name, m.Menu = "preview", "Preview", "Mods"
	if !w.previewFormTemplate(m) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	field := b.preview.textField()
	initial := strings.Repeat("a", inputLimit-1)
	field.set(initial)
	w.pasting = true
	typeText(w, "界")
	if field.text() != initial+"界" || strings.Contains(w.notice, "truncated") {
		t.Fatal("exact fit rejected")
	}
	keyboard(w, tcell.KeyCtrlJ)
	w.pasting = false
	if !strings.Contains(w.notice, "Paste truncated") || field.text() != initial+"界" || field.pos != inputLimit || b.instruction.text() != "" || !b.focus || b.history.Revision() != 1 || w.confirm != nil || w.busy != "" {
		t.Fatal("missing warning or changed draft", w.notice)
	}
}
