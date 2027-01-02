package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestPreviewSectionRemoval(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	if !w.previewDashboardTemplate(previewSections(t, "Details", "Original")) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	s := composerScreen(t, 100, 24)
	w.paint(s)
	typeText(w, "d")
	check := func(step string) {
		t.Helper()
		w.paint(s)
		got := screenText(s)
		if !strings.Contains(got, "Original") || strings.Contains(got, "Overview") {
			t.Errorf("%s lost Details body\n%s", step, got)
		}
		if dashboardKey(&b.preview.dashboard, tcell.KeyEnter) != "" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 {
			t.Fatalf("%s exposed an action in preview", step)
		}
	}
	check("selection")
	typeText(w, "Remove section First")
	for i, key := range []tcell.Key{tcell.KeyEnter, tcell.KeyCtrlZ, tcell.KeyCtrlY} {
		keyboard(w, key)
		if b.history.Revision() != uint64(i+2) {
			t.Fatal("expected revision", i+2, w.notice)
		}
		d := &b.preview.dashboard
		if len(d.cells) != 0 || len(d.shortcuts) != 0 {
			t.Fatal("stale targets survived revision", i+2)
		}
		check([]string{"removal", "undo", "redo"}[i])
	}
}
