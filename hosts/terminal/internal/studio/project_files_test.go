package studio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestProjectFilesLink(t *testing.T) {
	for _, mode := range []string{"open", "removed", "origin", "disabled", "empty", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Explorer", []mod.Component{{Kind: "navigate", Value: "project.files"}})
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Explorer", "explorer"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.dir = t.TempDir()
			path := filepath.Join(w.dir, "hello.ferro")
			if mode != "empty" {
				if err := os.WriteFile(path, []byte("local data"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.refreshSources()
			w.draft.set("private draft")
			w.attachment = "private notes"
			w.paint(composerScreen(t, 90, 26))
			original := w.active().local().dashboard
			count := len(w.layout.leaves())
			keyboard(w, tcell.KeyEnter)
			if mode == "empty" {
				if w.menu != "" || w.notice != "No Ferro files in this project" {
					t.Fatal(w.menu, w.notice)
				}
				return
			}
			if w.menu != "Project files" || len(w.options()) != 1 || w.options()[0].label != "hello.ferro" {
				t.Fatal(w.menu, w.notice)
			}
			typeText(w, "hello")
			switch mode {
			case "removed":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				w.refreshSources()
			case "origin":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "disabled":
				w.prefs.Panes = map[string]paneBinding{"source": {Disabled: true}}
			case "cancel":
				keyboard(w, tcell.KeyEscape)
			}
			if mode != "cancel" {
				keyboard(w, tcell.KeyEnter)
			}
			if mode == "open" {
				if w.active().Pane != "source" || w.active().local().pinned != "hello.ferro" || w.active().local().text != "local data" || w.layout.leaves()[w.focus-1].local().dashboard != original {
					t.Fatal(w.notice)
				}
			} else if len(w.layout.leaves()) != count || w.active().local().dashboard != original {
				t.Fatal("changed layout", w.notice)
			}
			if w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" {
				t.Fatal("altered chat")
			}
		})
	}
}
