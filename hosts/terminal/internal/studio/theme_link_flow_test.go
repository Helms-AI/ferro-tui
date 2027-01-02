package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestThemeLinkFlow(t *testing.T) {
	m, err := mod.Dashboard("Appearance", []mod.Component{{Kind: "navigate", Value: "themes.preview"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "appearance", "Appearance"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.config = t.TempDir()
	w.agents = nil
	w.prefs.Agent = "offline"
	w.prefs.Theme = "cobalt"
	w.persist()
	w.draft.set("private draft")
	w.attachment = "private notes"
	screen := composerScreen(t, 110, 32)
	check := func(menu, displayed, stored string) {
		t.Helper()
		w.paint(screen)
		if w.menu != menu || w.displayPalette().ID != displayed {
			t.Fatalf("expected menu %q and palette %q, got %q and %q (%s)", menu, displayed, w.menu, w.displayPalette().ID, w.notice)
		}
		prefs, err := loadSettings(w.config)
		if err != nil || prefs.Theme != stored || w.prefs.Theme != stored {
			t.Fatalf("expected %s in preferences and on disk, got %s and %s (%v)", stored, w.prefs.Theme, prefs.Theme, err)
		}
		if !saved.Current() || w.draft.text() != "private draft" || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("unexpected dashboard change, Chat change or dispatch", w.notice)
		}
	}
	preview := func() {
		t.Helper()
		keyboard(w, tcell.KeyEnter)
		check("Preview theme", "cobalt", "cobalt")
		keyboard(w, tcell.KeyDown)
		check("Preview theme", "cobalt-light", "cobalt")
	}
	check("", "cobalt", "cobalt")
	preview()
	keyboard(w, tcell.KeyEsc)
	check("", "cobalt", "cobalt")
	preview()
	keyboard(w, tcell.KeyEnter)
	check("", "cobalt-light", "cobalt-light")
}
