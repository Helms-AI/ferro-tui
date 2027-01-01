package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestPreviewTypingDashboard(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	if !w.previewDashboardTemplate(previewSections(t, "Details", "Second page")) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	s := composerScreen(t, 40, 14)
	w.paint(s)
	typeText(w, "d")
	w.paint(s)
	if !b.focus || b.instruction.text() != "" || !strings.Contains(screenText(s), "Second page") {
		t.Fatal("visible shortcut should still switch tabs", screenText(s))
	}
	typeText(w, "A")
	if b.focus || b.instruction.text() != "A" {
		t.Fatalf("first plain rune must start the instruction, got %q", b.instruction.text())
	}
	typeText(w, "dd the file count")
	w.paint(s)
	if b.instruction.text() != "Add the file count" || !strings.Contains(screenText(s), "Add the file count") || b.preview.dashboard.tabs["/1"] != 1 || b.history.Revision() != 1 {
		t.Fatal("typing must keep the instruction and leave the preview alone", screenText(s))
	}
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 2 || b.instruction.text() != "" || b.request.Prompt != "" || w.draft.text() != "private draft" {
		t.Fatal("expected a separate local edit on Enter", w.notice)
	}
}

func TestPreviewTypingPaste(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	scriptedChat(t, w, "unexpected dispatch", false)
	if !w.previewDashboardTemplate(previewSections(t, "Details", "Second page")) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	s := composerScreen(t, 100, 24)
	w.paint(s)
	if len(b.preview.dashboard.shortcuts) == 0 {
		t.Fatal("expected painted tab shortcuts")
	}
	w.pasting = true
	typeText(w, "describe")
	keyboard(w, tcell.KeyTab)
	typeText(w, "first")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Keep this Mod")
	keyboard(w, tcell.KeyEnter)
	w.pasting = false
	if b.focus || b.instruction.text() != "describe first Keep this Mod " || b.preview.dashboard.tabs["/1"] != 0 {
		t.Fatal("paste should stage plain text without activating shortcuts", b.instruction.text())
	}
	if w.menu != builderMenu || b.stage != builderChat || b.history.Revision() != 1 || b.replies != nil || b.request.Prompt != "" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || w.draft.text() != "private draft" {
		t.Fatal("paste must not send, save or execute", w.menu, w.notice)
	}
}

func TestPreviewTypingForm(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m := previewExample()
	m.ID, m.Name, m.Menu = "preview", "Preview", "Mods"
	if !w.previewFormTemplate(m) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	typeText(w, "Ada")
	w.pasting = true
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Lovelace")
	w.pasting = false
	if !b.focus || b.preview.textField() == nil || b.preview.textField().text() != "Ada Lovelace" || b.instruction.text() != "" || w.draft.text() != "private draft" {
		t.Fatal("form field lost typing or paste")
	}
}
