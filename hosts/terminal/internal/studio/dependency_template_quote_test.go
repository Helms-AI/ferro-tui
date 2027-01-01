package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestQuotedDependencyTemplate(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:brief"}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Desk using template QA", "desk"
	w, owner := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const ask = `Create missing workflow brief for dashboard "Desk using template QA" using template "mission planning".`
	w.draft.set(ask)
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || len(w.mods.builder.preview.entry.Fields) != 4 || w.draft.text() != ask || !owner.Current() {
		t.Fatal(w.menu, w.notice)
	}
}
