package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestExportDashboardMenuRoundTrip(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.mods.path = e.Path
	w.draft.set("preserve me")
	w.menuAt(modDetailMenu)
	manageOption(t, w, "Export template")
	s := composerScreen(t, 40, 14)
	w.paint(s)
	text := screenText(s)
	if !strings.Contains(text, "Path") || !strings.Contains(text, "Enter Review") {
		t.Fatal(text)
	}
	path := filepath.Join(t.TempDir(), "team views.json")
	typeText(w, path)
	keyboard(w, tcell.KeyEnter)
	if _, err := os.Stat(path); !os.IsNotExist(err) || w.confirm == nil {
		t.Fatal("export must wait for confirmation")
	}
	typeText(w, "y")
	w.menuAt("Mods")
	manageOption(t, w, "Open template file")
	typeText(w, path)
	keyboard(w, tcell.KeyEnter)
	if w.menu != templatePackMenu || len(w.mods.pack) != 1 {
		t.Fatal("export did not reopen", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.original != nil || b.preview.entry.Title != e.Title || b.preview.entry.ID != "preview" || w.draft.text() != "preserve me" || !e.Current() || len(w.mods.entries) != 1 {
		t.Fatal("registration changed or draft lost")
	}
}
