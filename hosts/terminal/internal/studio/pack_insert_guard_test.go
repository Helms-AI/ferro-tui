package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestPackInsertGuard(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	var designs []mod.Manifest
	for _, name := range []string{"First", "Second"} {
		m, err := mod.Dashboard(name, []mod.Component{{Kind: "navigate", Value: "agents.status"}})
		if err != nil {
			t.Fatal(err)
		}
		designs = append(designs, m)
	}
	w.openTemplatePack(designs)
	keyboard(w, tcell.KeyEnter)
	const ask = "Add pack template"
	typeText(w, ask)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Insert pack template" {
		t.Fatal(w.menu, w.notice)
	}
	typeText(w, "second")
	rows := w.options()
	if len(rows) != 1 {
		t.Fatal("missing second")
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != "Insert pack template" || !strings.Contains(w.notice, "Duplicate link") || b.history.Revision() != 1 {
		t.Fatal(w.menu, w.notice)
	}
	keyboard(w, tcell.KeyF2)
	if w.menu != "Insert pack template" {
		t.Fatal("escaped active draft")
	}
	keyboard(w, tcell.KeyEsc)
	rows[0].choose()
	if w.menu != builderMenu || b.instruction.text() != ask || b.history.Revision() != 1 || w.confirm != nil {
		t.Fatal("canceled picker changed draft")
	}
}
