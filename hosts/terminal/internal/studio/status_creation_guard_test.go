package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestStatusCreationGuard(t *testing.T) {
	for _, scenario := range []string{"cancel", "changed file"} {
		t.Run(scenario, func(t *testing.T) {
			w, _ := paneChatFixture(t)
			w.prefs.ModDirectory = t.TempDir()
			if err := w.prefs.save(w.config); err != nil {
				t.Fatal(err)
			}
			check := func() {
				t.Helper()
				assertPaneChatLocal(t, w)
				prefs, err := loadSettings(w.config)
				if err != nil || prefs.Panes["status"].active() || w.prefs.Panes["status"].active() || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || w.mods.builder.replies != nil || w.parallel.busy() {
					t.Fatal("bound Status or dispatched work", w.notice, err)
				}
			}
			w.draft.set("Replace the Status pane with a status report form")
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.preview.entry.Title != "Status report" || b.preview.entry.SchemaVersion != 1 || b.history.Revision() != 1 || b.original != nil || w.modNamed("status-report") != nil {
				t.Fatal("missing local Status report preview", w.menu, w.notice)
			}
			check()
			keyboard(w, tcell.KeyCtrlS)
			screen := composerScreen(t, 100, 28)
			w.paint(screen)
			if w.menu != wizardMenu || !strings.Contains(screenText(screen), "Review Status binding after save") || w.modNamed("status-report") != nil {
				t.Fatal("expected separate save review", screenText(screen))
			}
			check()
			keyboard(w, tcell.KeyEnter)
			finishRevisionScan(t, w)
			e := w.modNamed("status-report")
			if rows := w.options(); e == nil || !e.Current() || e.ChatEnabled || w.menu != "Bind Status" || w.choice <= 0 || w.choice >= len(rows) || rows[w.choice].label != e.Name {
				t.Fatal("expected the saved form selected for review", w.menu, w.notice)
			}
			check()
			switch scenario {
			case "cancel":
				keyboard(w, tcell.KeyEscape)
				if w.menu == "Bind Status" || w.modNamed(e.ID) == nil || !e.Current() {
					t.Fatal("cancel did not preserve the registered form", w.menu, w.notice)
				}
			case "changed file":
				external := e.Source + " "
				if err := os.WriteFile(e.Path, []byte(external), 0600); err != nil {
					t.Fatal(err)
				}
				keyboard(w, tcell.KeyEnter)
				if w.menu != "Bind Status" || w.options()[w.choice].detail != rejectedBinding || string(mustRead(t, e.Path)) != external {
					t.Fatal("expected changed file rejection", w.menu, w.notice)
				}
			}
			check()
		})
	}
}
