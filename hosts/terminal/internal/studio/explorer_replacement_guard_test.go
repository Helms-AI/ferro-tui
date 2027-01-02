package studio

import (
	"os"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestExplorerReplacementGuards(t *testing.T) {
	for _, mode := range []string{"cancel then ordinary save", "changed before scan delivery"} {
		t.Run(mode, func(t *testing.T) {
			w, e := paneChatFixture(t)
			w.prefs.ModDirectory = t.TempDir()
			prior := paneBinding{Dashboard: e.ID, Path: e.Path}
			w.prefs.Panes["files"] = prior
			if err := w.prefs.save(w.config); err != nil {
				t.Fatal(err)
			}
			check := func() {
				t.Helper()
				assertPaneChatLocal(t, w)
				saved, err := loadSettings(w.config)
				if err != nil || w.prefs.Panes["files"] != prior || saved.Panes["files"] != prior || !e.Current() {
					t.Fatal("original binding or dashboard changed", w.notice, err)
				}
			}
			preview := func(request string) {
				t.Helper()
				w.draft.set(request)
				keyboard(w, tcell.KeyEnter)
				check()
				b := &w.mods.builder
				if w.menu != builderMenu || b.preview.entry.Title != "Project explorer" || b.original != nil || b.request.Prompt != "" || b.replies != nil || len(w.layout.leaves()) != 1 || w.modNamed("project-explorer") != nil {
					t.Fatal("missing isolated Project explorer preview", w.menu, w.notice)
				}
			}
			preview("Replace the current project explorer with something better")
			if mode == "cancel then ordinary save" {
				if w.mods.builder.focus {
					keyboard(w, tcell.KeyEscape)
				}
				keyboard(w, tcell.KeyEscape)
				if w.mods.builder.stage != builderDiscard {
					t.Fatal("missing discard review")
				}
				typeText(w, "y")
				check()
				if w.menu != "" {
					t.Fatal("discard did not return to Chat", w.menu)
				}
				preview("Build me a project explorer beside Chat")
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu {
				t.Fatal("expected save review", w.menu, w.notice)
			}
			check()
			keyboard(w, tcell.KeyEnter)
			if w.mods.events == nil {
				t.Fatal("missing registration scan", w.notice)
			}
			if mode == "cancel then ordinary save" {
				finishRevisionScan(t, w)
				if w.menu == "Bind Project" || w.active().Mod != "project-explorer" {
					t.Fatal("replacement intent survived discard", w.menu, w.notice)
				}
			} else {
				// Mutate after the scanner has captured the saved file but before the
				// host accepts its result, deterministically exercising a stale snapshot.
				timeout := time.After(4 * time.Second)
				changed := false
				for w.mods.events != nil {
					select {
					case event := <-w.mods.events:
						if event.done {
							for _, entry := range event.entries {
								if entry.ID == "project-explorer" {
									if err := os.WriteFile(entry.Path, []byte(entry.Source+" "), 0600); err != nil {
										t.Fatal(err)
									}
									changed = true
								}
							}
						}
						w.receiveMods(event)
					case <-timeout:
						t.Fatal("registration scan timed out")
					}
				}
				if !changed || w.menu == "Bind Project" || w.active().Mod == "project-explorer" || w.notice == "" {
					t.Fatal("changed dashboard accepted or no warning", w.menu, w.notice)
				}
			}
			check()
		})
	}
}
