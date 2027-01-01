package studio

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardNameGuard(t *testing.T) {
	for _, mode := range []string{"name", "id", "explicit", "claimed"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			register := func(name, id string) {
				t.Helper()
				m, err := mod.Dashboard(name, []mod.Component{{Kind: "text", Value: "Existing dashboard"}})
				if err != nil {
					t.Fatal(err)
				}
				m.Name, m.ID = name, id
				if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
			}
			if mode == "id" {
				register("Existing", "project-board")
			} else {
				register("Project board", "existing")
			}
			w.previewNamedDashboard("Project board")
			b := &w.mods.builder
			if w.menu != builderMenu || b.preview.entry.Title != "Project board" {
				t.Fatal("missing draft", w.notice)
			}
			original, _ := b.history.Current()
			if mode == "explicit" {
				keyboard(w, tcell.KeyTab)
				typeText(w, "Keep as Project board")
				keyboard(w, tcell.KeyEnter)
				if w.menu != builderMenu || b.instruction.text() != "Keep as Project board" || !strings.Contains(w.notice, "already in use") {
					t.Fatal("explicit collision silently renamed", w.menu, w.notice)
				}
				keyboard(w, tcell.KeyCtrlU)
				typeText(w, "Keep as Weekly")
				keyboard(w, tcell.KeyEnter)
				if m := w.mods.wizard.manifest(); w.menu != wizardMenu || m.Name != "Weekly" || m.Title != "Weekly" || m.ID != "weekly" {
					t.Fatal("explicit name changed", m.Name, m.Title, w.notice)
				}
				return
			}
			for attempt := 0; attempt < 2; attempt++ {
				keyboard(w, tcell.KeyCtrlS)
				m := w.mods.wizard.manifest()
				if w.menu != wizardMenu || w.mods.wizard.step != 5 || m.Name != "Project board 2" || m.ID != "project-board-2" || m.Title != m.Name || !reflect.DeepEqual(m.View, original.View) {
					t.Fatalf("review %d got name %q id %q title %q: %s", attempt, m.Name, m.ID, m.Title, w.notice)
				}
				if attempt == 0 {
					keyboard(w, tcell.KeyEscape)
					current, ok := b.history.Current()
					if w.menu != builderMenu || !ok || b.history.Revision() != 1 || !reflect.DeepEqual(current, original) || b.preview.entry.Title != original.Title {
						t.Fatal("review mutated draft")
					}
				}
			}
			if mode == "claimed" {
				register("Project board 2", "another-id")
				w.notice = ""
				keyboard(w, tcell.KeyEnter)
				if w.menu != wizardMenu || !strings.Contains(w.notice, "already in use") || w.mods.wizard.manifest().Name != "Project board 2" || b.history.Revision() != 1 {
					t.Fatal("accepted or silently renamed stale suggestion", w.menu, w.notice)
				}
				if _, err := os.Stat(filepath.Join(w.prefs.ModDirectory, "project-board-2")); !os.IsNotExist(err) {
					t.Fatal("conflict wrote a file", err)
				}
			}
		})
	}
}
