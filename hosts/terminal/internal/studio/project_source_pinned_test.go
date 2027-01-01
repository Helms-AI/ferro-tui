package studio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestProjectFilesReusePinnedSource(t *testing.T) {
	m, err := mod.Dashboard("Explorer", []mod.Component{{Kind: "navigate", Value: "project.files"}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Explorer", "explorer"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.dir = t.TempDir()
	for _, file := range []string{"alpha.ferro", "beta.ferro"} {
		if err := os.WriteFile(filepath.Join(w.dir, file), []byte(file+"\nmatch first\nline\nmatch last\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	w.refreshSources()
	w.prefs.Panes = map[string]paneBinding{"files": {Dashboard: e.ID, Path: e.Path}}
	w.layout, w.focus = node{Pane: "files"}, 0
	w.openFile("alpha.ferro", true)
	other := w.active().local()
	other.find("first")
	w.openFile("beta.ferro", true)
	target := w.active().local()
	target.find("match")
	target.next(1)
	w.focus = 0
	screen := composerScreen(t, 180, 32)
	w.paint(screen)
	before := w.layout.leaves()
	if len(before) != 3 || target.line != 4 || other.line != 2 {
		t.Fatal("missing pinned search positions")
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != projectFilesMenu {
		t.Fatal(w.menu, w.notice)
	}
	typeText(w, "beta")
	if results := w.options(); len(results) != 1 || results[0].label != "beta.ferro" {
		t.Fatal("expected beta.ferro")
	}
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	after := w.layout.leaves()
	if len(after) != len(before) {
		t.Fatalf("opening a pinned file split the layout from %d to %d panes", len(before), len(after))
	}
	if w.menu != "" || w.focus != 2 || w.active() != before[2] || w.active().local() != target || target.pinned != "beta.ferro" || target.query != "match" || target.line != 4 || target.match != 1 {
		t.Fatal("did not focus the existing search match", w.focus, w.notice)
	}
	if after[1] != before[1] || after[1].local() != other || other.pinned != "alpha.ferro" || other.query != "first" || other.line != 2 {
		t.Fatal("changed the other pinned source")
	}
}
