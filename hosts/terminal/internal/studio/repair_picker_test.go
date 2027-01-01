package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestRepairFromDiagnosis(t *testing.T) {
	for _, kind := range []string{"dashboard", "workflow"} {
		t.Run(kind, func(t *testing.T) {
			w, target := workflowLookupFixture(t)
			if kind == "dashboard" {
				w, target = offlineRevisionFixture(t, "chat")
			}
			m, err := mod.Dashboard("Broken", []mod.Component{{Kind: "navigate", Value: kind + ":lost"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "broken", "Broken"
			if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{entries: entries, done: true})
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set("Diagnose Mod Broken")
			w.attachment = "private"
			w.submit()
			s := composerScreen(t, 80, 26)
			w.paint(s)
			if !strings.Contains(screenText(s), "r Repair") {
				t.Fatal("no repair shortcut", w.menu, w.notice)
			}
			typeText(w, "r")
			if w.menu != "Repair link" || len(w.options()) != 1 {
				t.Fatal(w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Choose replacement" {
				t.Fatal(w.menu, w.notice)
			}
			typeText(w, target.ID)
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.history.Revision() != 2 || b.preview.entry.View[0].Value != kind+":"+target.ID || w.confirm != nil || w.busy != "" || w.attachment != "private" {
				t.Fatal(w.menu, w.notice)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if b.preview.entry.View[0].Value != kind+":lost" || !w.modNamed("broken").Current() {
				t.Fatal("lost source or undo")
			}
		})
	}
}
