package studio

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardCompositionView(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	path, err := filepath.Abs("../../../../docs/examples/team-dashboards.json")
	if err != nil {
		t.Fatal(err)
	}
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Open dashboard templates from " + path)
	w.submit()
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "Release Watch" {
		t.Fatal("missing Release Watch", w.menu, w.notice)
	}
	s := composerScreen(t, 130, 34)
	w.paint(s)
	for i, edit := range []string{"Add pack template Mod operations as a section", "Add the file count"} {
		typeText(w, edit)
		keyboard(w, tcell.KeyEnter)
		if b.history.Revision() != uint64(i+2) {
			t.Fatal(edit, w.notice)
		}
		w.paint(s)
	}
	linkRow, filesRow := -1, -1
	for i, row := range strings.Split(screenText(s), "\n") {
		if strings.Contains(row, "Open Paused Mods · Preview") {
			linkRow = i
		}
		if strings.Contains(row, "Ferro files") {
			filesRow = i
		}
	}
	if linkRow < 0 || filesRow <= linkRow {
		t.Fatalf("expected file count below intact navigation link, link row %d, files row %d\n%s", linkRow, filesRow, screenText(s))
	}
}
