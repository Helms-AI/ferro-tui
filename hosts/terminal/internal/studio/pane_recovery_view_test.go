package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestPanePickerNarrowRecovery(t *testing.T) {
	w, form, _ := statusInputFixture(t)
	t.Cleanup(w.mods.stop)
	m, err := decodeDashboardDesign(roundTripDashboard)
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Title = "release", "Release", "Engineering release checks across the entire workspace"
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	dashboard := w.modNamed(m.ID)
	if dashboard == nil || !dashboard.Current() {
		t.Fatal("missing dashboard")
	}
	w.menuAt("Pane bindings")
	manageOption(t, w, "Status")
	screen := composerScreen(t, 40, 14)
	for _, row := range w.options() {
		if row.label == m.Title {
			break
		}
		keyboard(w, tcell.KeyDown)
	}
	if w.options()[w.choice].label != m.Title {
		t.Fatal("dashboard not selected")
	}
	w.paint(screen)
	if !strings.Contains(screenText(screen), "clears form input") {
		t.Fatal(screenText(screen))
	}
	if err := os.WriteFile(dashboard.Path, []byte(dashboard.Source+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Bind Status" || w.prefs.Panes["status"].Form != form.ID {
		t.Fatal("stale choice replaced Status")
	}
	w.notice = "Reloaded"
	w.paint(screen)
	if text := screenText(screen); !strings.Contains(text, "Reopen") || !strings.Contains(text, "clears form input") {
		t.Fatal(text)
	}
}
