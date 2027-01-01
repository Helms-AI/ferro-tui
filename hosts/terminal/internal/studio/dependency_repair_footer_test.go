package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyRepairFooter(t *testing.T) {
	w, _ := workflowLookupFixture(t)
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:old-gate"}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Desk", "desk"
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Show dependencies for dashboard Desk")
	keyboard(w, tcell.KeyEnter)
	for cols := 40; cols < 96; cols++ {
		hint := w.footer(cols)
		if !strings.Contains(hint, "Ctrl+R Repair") || width(hint) > cols-2 {
			t.Fatalf("width %d %q", cols, hint)
		}
	}
	typeText(w, "unmatched")
	if strings.Contains(w.footer(60), "Repair") {
		t.Fatal("repair offered without selection")
	}
}
