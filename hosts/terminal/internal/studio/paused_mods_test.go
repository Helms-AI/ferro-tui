package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestPausedModPicker(t *testing.T) {
	for _, mode := range []string{"open", "stale", "empty"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			w := newPointerTest(t, "Chat").workspace
			t.Cleanup(w.mods.stop)
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(root, "weather")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "mod.json")
			write := func(src string) {
				if err := os.WriteFile(path, []byte(src), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode != "empty" {
				write("?secret")
			}
			if err := w.modCatalog().AddRoot(root); err != nil {
				t.Fatal(err)
			}
			scan := func() {
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
			}
			scan()
			typeText(w, "Which Mods are paused?")
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Paused Mods" || w.busy != "" {
				t.Fatal("missing offline picker", w.notice)
			}
			screen := composerScreen(t, 60, 16)
			w.paint(screen)
			content := screenText(screen)
			if mode == "empty" {
				if !strings.Contains(content, "No paused Mods") || w.filterMenu() {
					t.Fatal(content)
				}
				return
			}
			if !strings.Contains(content, "weather/mod.json") || strings.Contains(content, "secret") {
				t.Fatal(content)
			}
			typeText(w, "weather")
			if len(w.options()) != 1 || w.query.text() != "weather" {
				t.Fatal("picker did not filter")
			}
			if mode == "stale" {
				write("!changed")
				scan()
				keyboard(w, tcell.KeyEnter)
				if w.menu != "Paused Mods" || !strings.Contains(w.notice, "changed") {
					t.Fatal("stale row followed", w.menu, w.notice)
				}
				return
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != modDetailMenu || w.selectedMod() == nil || w.selectedMod().Path != path {
				t.Fatal("wrong target", w.menu)
			}
			keyboard(w, tcell.KeyEnter)
			if w.mods.edit == nil || w.mods.edit.issue == nil {
				t.Fatal("missing diagnostic")
			}
		})
	}
}
