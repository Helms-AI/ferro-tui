package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestRepairPickerGuard(t *testing.T) {
	for _, mode := range []string{"stale source", "stale target", "recovered", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			w, target := workflowLookupFixture(t)
			register := func(m mod.Manifest) {
				t.Helper()
				if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
			}
			board, err := mod.Dashboard("Quality", []mod.Component{{Kind: "navigate", Value: "workflow:old-gate"}})
			if err != nil {
				t.Fatal(err)
			}
			board.Name, board.ID = "Quality", "quality"
			register(board)
			source := *w.modNamed(board.ID)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set("Diagnose Mod Quality")
			w.submit()
			if w.menu != diagnosisMenu {
				t.Fatal(w.menu, w.notice)
			}
			typeText(w, "r")
			if w.menu != "Repair link" || len(w.options()) != 1 {
				t.Fatal("expected one missing link", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Choose replacement" || len(w.options()) != 1 {
				t.Fatal("expected one replacement", w.menu, w.notice)
			}
			switch mode {
			case "stale source", "stale target":
				e := source
				if mode == "stale target" {
					e = target
				}
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
				if e.Current() {
					t.Fatal("fixture failed to change file")
				}
			case "recovered":
				restored := target.Manifest
				restored.ID, restored.Name = "old-gate", "Recovered"
				register(restored)
				if _, err := w.verifiedWorkflowSource("old-gate"); err != nil {
					t.Fatal(err)
				}
			}
			before, err := os.ReadFile(source.Path)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "cancel" {
				keyboard(w, tcell.KeyEscape)
				if w.menu == "Choose replacement" {
					t.Fatal("dismissal left picker open")
				}
			} else {
				keyboard(w, tcell.KeyEnter)
			}
			after, err := os.ReadFile(source.Path)
			if err != nil || string(before) != string(after) {
				t.Fatal("source changed", err)
			}
			if w.menu == builderMenu || w.mods.builder.history.Revision() != 0 || w.confirm != nil || w.attachment != "private notes" || w.busy != "" || w.mods.builder.request.Prompt != "" {
				t.Fatal("unexpected repair or context change", w.menu, w.notice)
			}
		})
	}
}
