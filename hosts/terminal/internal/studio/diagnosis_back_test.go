package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestBackRechecksBrokenDashboard(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:lost"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	scan := func() {
		entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		w.receiveMods(modEvent{entries: entries, done: true})
	}
	scan()
	w.browseBrokenLinks()
	typeText(w, "des")
	keyboard(w, tcell.KeyEnter)
	if w.menu != diagnosisMenu {
		t.Fatal(w.menu, w.notice)
	}
	saved, err := mod.PromptWorkflow("Local")
	if err != nil {
		t.Fatal(err)
	}
	saved.ID, saved.Name = "lost", "Found"
	if err := w.modCatalog().Create(t.TempDir(), saved); err != nil {
		t.Fatal(err)
	}
	scan()
	keyboard(w, tcell.KeyEscape)
	if w.menu != linkHealthMenu || len(w.mods.library) > 0 || len(w.options()) > 0 || w.choice != 0 {
		t.Fatal("expected refreshed empty list", w.menu, w.choice, w.notice)
	}
}
