package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestRepairFromSaveReview(t *testing.T) {
	w, target := workflowLookupFixture(t)
	t.Cleanup(w.mods.builder.stop)
	board, err := mod.Dashboard("Overview", []mod.Component{{Kind: "navigate", Value: "workflow:lost"}})
	if err != nil {
		t.Fatal(err)
	}
	w.prefs.ModDirectory = t.TempDir()
	folder := t.TempDir()
	if !w.previewDashboardTemplate(board) {
		t.Fatal(w.notice)
	}
	const pending = "Add the file count"
	keyboard(w, tcell.KeyTab)
	typeText(w, pending)
	keyboard(w, tcell.KeyCtrlS)
	keyboard(w, tcell.KeyCtrlE)
	for _, value := range []string{"Delivery desk", folder, "Team"} {
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, value)
		keyboard(w, tcell.KeyEnter)
	}
	// Builder-backed wizards skip placement. Exercise the same placement state as a full wizard.
	w.wizardStep(4)
	keyboard(w, tcell.KeyDown)
	typeText(w, "Reports")
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 40, 14)
	draw := func() string { w.paint(s); return screenText(s) }
	b := &w.mods.builder
	checkReview := func(link string) {
		t.Helper()
		z := w.mods.wizard
		m := z.manifest()
		if w.menu != wizardMenu || z.step != 5 || !z.fromBuilder || z.showJSON || m.Name != "Delivery desk" || m.Title != m.Name || m.Menu != "Team" || z.folder != folder || m.Before != "Reports" || len(m.View) != 1 || m.View[0].Value != link || b.instruction.text() != pending {
			t.Fatal("incorrect save review", w.menu, w.notice, m, z.folder, b.instruction.text())
		}
	}
	checkReview("workflow:lost")
	if text := draw(); !strings.Contains(text, "Workflow · lost · Missing") {
		t.Fatal(text)
	}
	keyboard(w, tcell.KeyCtrlR)
	if text := draw(); w.menu != builderMenu || !strings.Contains(text, "Repair link") {
		t.Fatal("missing repair picker", text)
	}
	keyboard(w, tcell.KeyEnter)
	if text := draw(); !strings.Contains(text, "Choose replacement") || !strings.Contains(text, target.Name) {
		t.Fatal("expected workflow replacement", text)
	}
	keyboard(w, tcell.KeyEnter)
	checkReview("workflow:brief")
	if text := draw(); strings.Contains(text, "lost") || !strings.Contains(text, "Workflow · brief") {
		t.Fatal("stale dependency summary", text)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || b.history.Revision() != 2 || b.preview.entry.View[0].Value != "workflow:brief" {
		t.Fatal("lost repaired preview", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if b.history.Revision() != 3 || b.preview.entry.View[0].Value != "workflow:lost" || b.instruction.text() != pending {
		t.Fatal("undo lost the original link or pending instruction")
	}
	for _, dir := range []string{folder, w.prefs.ModDirectory} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("unexpected write", dir, err)
		}
	}
	if !target.Current() || len(w.mods.entries) != 1 || w.busy != "" || b.request.Prompt != "" || len(w.runs.latest) != 0 || w.draft.text() != "private draft" || w.attachment != "private notes" {
		t.Fatal("repair changed files, dispatched work or consumed Chat")
	}
}
