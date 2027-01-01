package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestRepairInlineWithMouse(t *testing.T) {
	w, e := workflowLookupFixture(t)
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:lost"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{entries: entries, done: true})
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Edit dashboard Desk: Repair broken links")
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 40, 14)
	click := func(label string) {
		t.Helper()
		w.paint(s)
		for y, row := range strings.Split(screenText(s), "\n") {
			if strings.Contains(row, "▌") && strings.Contains(row, label) {
				for _, mask := range []tcell.ButtonMask{tcell.Button1, tcell.ButtonNone} {
					w.mouse(s, tcell.NewEventMouse(3, y, mask, tcell.ModNone))
				}
				return
			}
		}
		t.Fatal("missing selectable row", label, screenText(s))
	}
	click("lost")
	click(e.Name)
	b := &w.mods.builder
	if b.preview.entry.View[0].Value != "workflow:"+e.ID || b.history.Revision() != 2 || !w.modNamed("desk").Current() || w.busy != "" {
		t.Fatal("wrong repair", w.notice)
	}
}
