package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestReplacedChatProtectsDraft(t *testing.T) {
	w := newPointerTest(t, "Chat").workspace
	w.draft.set("kept")
	w.prefs.Panes = map[string]paneBinding{"chat": {Disabled: true}}
	w.pasting = true
	w.key(tcell.NewEventKey(tcell.KeyRune, 'x', 0))
	w.pasting = false
	keyboard(w, tcell.KeyCtrlU)
	if w.activeComposer() != nil || w.draft.text() != "kept" {
		t.Fatal("replaced Chat accepted draft input")
	}
	keyboard(w, tcell.KeyF5)
	if w.menu != "Settings" {
		t.Fatal("settings unavailable")
	}
}
func TestChatStyleOption(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.draft.set("unchanged")
	w.paint(p.screen)
	before := w.draft.columns
	w.presentationOptions()[0].choose()
	w.paint(p.screen)
	saved, err := loadSettings(w.config)
	if err != nil || saved.ChatStyle != "compact" || w.draft.columns <= before || w.draft.text() != "unchanged" {
		t.Fatalf("compact style not applied or saved: %d %d %v", before, w.draft.columns, err)
	}
	w.presentationOptions()[0].choose()
	w.paint(p.screen)
	if w.draft.columns != before {
		t.Fatal("comfortable style did not restore")
	}
}
