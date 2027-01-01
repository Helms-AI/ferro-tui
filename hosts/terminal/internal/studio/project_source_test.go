package studio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestExplorerFollowsSource(t *testing.T) {
	for _, removed := range []bool{true, false} {
		m, err := mod.Dashboard("Explorer", []mod.Component{{Kind: "navigate", Value: "project.files"}})
		if err != nil {
			t.Fatal(err)
		}
		m.Name, m.ID = "Explorer", "explorer"
		w, e := withMod(t, m, nil)
		t.Cleanup(w.mods.stop)
		w.dir = t.TempDir()
		for _, file := range []string{"first.ferro", "second.ferro"} {
			if err := os.WriteFile(filepath.Join(w.dir, file), []byte("contents "+file), 0600); err != nil {
				t.Fatal(err)
			}
		}
		w.refreshSources()
		w.prefs.Panes = map[string]paneBinding{"files": {Dashboard: e.ID, Path: e.Path}}
		w.layout = node{Pane: "files"}
		w.layout.divide("row", "source")
		w.focus = 0
		w.file = 0
		w.preview()
		w.paint(composerScreen(t, 104, 25))
		source := w.layout.B
		keyboard(w, tcell.KeyEnter)
		typeText(w, "second")
		if w.menu != projectFilesMenu || len(w.options()) != 1 {
			t.Fatal(w.menu, w.notice)
		}
		if removed {
			if err := os.Remove(filepath.Join(w.dir, "second.ferro")); err != nil {
				t.Fatal(err)
			}
		}
		keyboard(w, tcell.KeyEnter)
		if removed {
			if w.file != 0 || w.source != "contents first.ferro" || w.focus != 0 || len(w.layout.leaves()) != 2 {
				t.Fatal("failed open changed workspace")
			}
			continue
		}
		if len(w.layout.leaves()) != 2 || w.active() != source || w.file != 1 || w.source != "contents second.ferro" || source.local().pinned != "" {
			t.Fatal("duplicate split or wrong file", len(w.layout.leaves()), w.file, w.source, w.notice)
		}
	}
}
