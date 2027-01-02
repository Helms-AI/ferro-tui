package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPackTabRedoSelection(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	pack, err := mod.LoadDashboardTemplates("../../../../docs/examples/team-dashboards.json")
	if err != nil {
		t.Fatal(err)
	}
	w.openTemplatePack(pack)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "Release Watch" {
		t.Fatal("missing initial dashboard", w.notice)
	}
	s := composerScreen(t, 130, 34)
	w.paint(s)
	if b.focus {
		keyboard(w, tcell.KeyTab)
	}
	typeText(w, "Add pack template")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Insert pack template" {
		t.Fatal("missing insertion picker", w.notice)
	}
	typeText(w, "Mod operations")
	keyboard(w, tcell.KeyTab)
	check := func(revision uint64, added bool) {
		t.Helper()
		d := &b.preview.dashboard
		if w.menu != builderMenu || b.history.Revision() != revision || len(d.cells) != 0 || len(d.shortcuts) != 0 {
			t.Fatalf("revision %d did not clear stale hit targets: %s, %d cells", revision, w.menu, len(d.cells))
		}
		w.paint(s)
		text := screenText(s)
		paused := strings.Contains(text, "Open Paused Mods · Preview")
		tests := strings.Contains(text, "Run tests · Preview")
		if paused != added || tests == added || added && d.tabs["/0"] != 1 {
			t.Fatalf("revision %d expected Mod operations selected=%t, got tabs %v, paused link=%t, tests button=%t", revision, added, d.tabs, paused, tests)
		}
		for _, cell := range d.cells {
			if cell.action != "" || cell.target != "" && cell.count == 0 {
				t.Fatal("active action in preview")
			}
		}
		if w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.runs.latest) != 0 || w.draft.text() != "private draft" {
			t.Fatal("unexpected dispatch or Chat change")
		}
	}
	check(2, true)
	keyboard(w, tcell.KeyCtrlZ)
	check(3, false)
	keyboard(w, tcell.KeyCtrlY)
	check(4, true)
}
