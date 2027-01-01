package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowStepPickerBundled(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.modChat("Create a workflow called Launch using template mission-planning")
	b := &w.mods.builder
	b.focus = false
	b.instruction.set("Add a workflow step")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Add workflow step" {
		t.Fatal(w.menu, w.notice)
	}
	typeText(w, "mission-planning")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Add workflow step" || w.notice == "" || b.history.Revision() != 1 {
		t.Fatal("duplicate was accepted")
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "status-report")
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || !strings.Contains(b.preview.entry.Template, "## Status report") || b.history.Revision() != 2 || b.instruction.text() != "" {
		t.Fatal("no status report", w.notice)
	}
}
