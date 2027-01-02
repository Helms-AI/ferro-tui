package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestNamedThemeFlow(t *testing.T) {
	chat, _ := templatePreviewFixture(t)
	chat.layout, chat.focus = node{Pane: "chat"}, 0
	chat.attachment = "private notes"
	chat.draft.set("Build a dashboard with a link to theme Cobalt")
	keyboard(chat, tcell.KeyEnter)
	b := &chat.mods.builder
	view := b.preview.entry.View
	if chat.menu != builderMenu || len(view) != 1 || view[0].Kind != "navigate" || view[0].Value != "theme:cobalt" {
		t.Fatal("expected local dashboard preview with a Cobalt link", chat.menu, chat.notice)
	}
	var d dashboardView
	text := dashboardScreen(t, &d, chat, &b.preview.entry, 60, 8, true)
	if !strings.Contains(text, "Cobalt") || dashboardKey(&d, tcell.KeyEnter) != "" || d.click(2, 0) != "" {
		t.Fatal("preview should show an inert Cobalt link", text)
	}
	if chat.attachment != "private notes" || chat.confirm != nil || chat.busy != "" || len(chat.history) != 0 || b.request.Prompt != "" || b.replies != nil || len(chat.mods.entries) != 0 {
		t.Fatal("unexpected registration, dispatch or context change")
	}
	m := b.preview.entry.Manifest
	m.ID, m.Name = "appearance", "Appearance"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.config = t.TempDir()
	w.agents = nil
	w.prefs.Agent = "offline"
	w.prefs.Theme = "ferro"
	w.persist()
	w.draft.set("private draft")
	w.attachment = "private attachment"
	screen := composerScreen(t, 110, 32)
	w.paint(screen)
	check := func(menu, stored string) {
		t.Helper()
		w.paint(screen)
		if w.menu != menu || w.displayPalette().ID != "cobalt" {
			t.Fatal("expected Cobalt", menu, w.menu, w.displayPalette().ID, w.notice)
		}
		prefs, err := loadSettings(w.config)
		if err != nil || prefs.Theme != stored || w.prefs.Theme != stored {
			t.Fatalf("expected %s in settings, got %s on disk and %s in memory (%v)", stored, prefs.Theme, w.prefs.Theme, err)
		}
		if !saved.Current() || w.draft.text() != "private draft" || w.attachment != "private attachment" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("unexpected dashboard change, Chat change or dispatch", w.notice)
		}
	}
	keyboard(w, tcell.KeyEnter)
	check("Preview theme", "ferro")
	keyboard(w, tcell.KeyEnter)
	check("", "cobalt")
}
