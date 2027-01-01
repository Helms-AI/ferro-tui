package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestBuiltinTemplateDetails(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("/mod templates")
	w.attachment = "private notes"
	screen := composerScreen(t, 40, 14)
	draw := func() string { w.paint(screen); return screenText(screen) }
	keyboard(w, tcell.KeyEnter)
	if w.menu != dashboardTemplatesMenu {
		t.Fatal("missing template picker", w.notice)
	}
	first := draw()
	for _, hint := range []string{"Tab Details", "Enter Preview"} {
		if !strings.Contains(first, hint) {
			t.Errorf("missing %q at 40x14\n%s", hint, first)
		}
	}
	choice := -1
	for i, row := range w.options() {
		if row.label == "Workspace launcher" {
			choice = i
			break
		}
	}
	if choice < 0 {
		t.Fatal("missing Workspace launcher")
	}
	for i := 0; i < choice; i++ {
		keyboard(w, tcell.KeyDown)
	}
	if w.choice != choice || !strings.Contains(draw(), "Workspace launcher") {
		t.Fatal("could not highlight launcher", draw())
	}
	keyboard(w, tcell.KeyTab)
	if w.menu != "Template details" {
		t.Fatal("missing template details", w.menu, w.notice)
	}
	text := draw()
	for _, line := range []string{"Opens · Saved layouts", "Opens · Theme picker"} {
		if !strings.Contains(text, line) {
			t.Errorf("missing %q in initial details\n%s", line, text)
		}
	}
	for i := 0; i < 20 && !strings.Contains(text, "Opens · Agent activity"); i++ {
		keyboard(w, tcell.KeyDown)
		text = draw()
	}
	if !strings.Contains(text, "Opens · Agent activity") {
		t.Fatal("last link unreachable", text)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Template details" || w.mods.builder.history.Revision() != 0 || w.confirm != nil {
		t.Fatal("Enter activated a detail", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != dashboardTemplatesMenu || w.choice != choice || !strings.Contains(draw(), "Workspace launcher") {
		t.Fatal("lost launcher selection", w.menu, w.choice)
	}
	files, err := os.ReadDir(w.prefs.ModDirectory)
	if err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.draft.text() != "/mod templates" || w.attachment != "private notes" || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || w.mods.builder.replies != nil {
		t.Fatal("details wrote, changed Chat, or dispatched work", err, w.notice)
	}
}
