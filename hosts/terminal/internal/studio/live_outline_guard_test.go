package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestLiveOutlineGuard(t *testing.T) {
	for _, pane := range []string{"mod", "tools"} {
		for _, state := range []string{"current", "unpainted", "changed file", "changed digest", "ambiguous path"} {
			t.Run(pane+"/"+state, func(t *testing.T) {
				w, e := offlineRevisionFixture(t, pane)
				w.draft.set("unsent Chat draft")
				w.attachmentName, w.attachment = "notes.txt", "unsent attachment"
				leaf := w.active()
				screen := composerScreen(t, 40, 14)
				if state != "unpainted" {
					w.paint(screen)
					if w.editableDashboard(leaf) == nil {
						t.Fatal("fixture missing focused dashboard", screenText(screen))
					}
				}
				expected := e.Source
				switch state {
				case "changed file":
					expected += " "
					if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
						t.Fatal(err)
					}
				case "changed digest":
					w.mods.entries[0].Digest = "new digest"
				case "ambiguous path":
					duplicate := e
					duplicate.ID, duplicate.Name = "other", "Other"
					w.mods.entries = append(w.mods.entries, duplicate)
				}
				typeText(w, "?")
				if state == "current" {
					if w.menu != dashboardInspector || !w.mods.inspection.source.matches(&e) {
						t.Fatal("expected outline of painted dashboard", w.menu, w.notice)
					}
					w.paint(screen)
					if got := screenText(screen); !strings.Contains(got, "Build project") || strings.Contains(got, "unsent") {
						t.Fatal("wrong or unscoped outline", got)
					}
					keyboard(w, tcell.KeyEscape)
				} else if w.mods.inspection.source.id != "" {
					t.Fatal("captured stale dashboard")
				}
				if w.menu != "" || w.active() != leaf || w.draft.text() != "unsent Chat draft" || w.attachmentName != "notes.txt" || w.attachment != "unsent attachment" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || len(w.history) != 0 || w.mods.builder.history.Revision() != 0 {
					t.Fatal("outline changed pane, Chat context, or started work", w.menu, w.notice)
				}
				if string(mustRead(t, e.Path)) != expected {
					t.Fatal("outline changed the dashboard file")
				}
			})
		}
	}
}
