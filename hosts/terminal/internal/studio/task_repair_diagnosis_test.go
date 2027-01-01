package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskRepairFromDiagnosis(t *testing.T) {
	for _, mode := range []string{"repair", "unknown", "stale", "healthy"} {
		t.Run(mode, func(t *testing.T) {
			status := "in progress"
			if mode == "unknown" {
				status = "private custom status"
			}
			if mode == "healthy" {
				status = "Done"
			}
			m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Private item", status}}}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			w.draft.set("Diagnose Mod Desk")
			w.submit()
			screen := composerScreen(t, 46, 18)
			w.paint(screen)
			text := screenText(screen)
			offered := mode == "repair" || mode == "stale"
			if w.menu != diagnosisMenu || strings.Contains(strings.ToLower(text), "private") || strings.Contains(text, "t Repair tasks") != offered || (mode == "unknown" && !strings.Contains(strings.ToLower(text), "row 1")) {
				t.Fatal("wrong diagnosis", text)
			}
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			typeText(w, "t")
			if mode != "repair" {
				if w.menu != diagnosisMenu || w.confirm != nil || w.mods.builder.history.Revision() != 0 {
					t.Fatal("unsafe repair", w.notice)
				}
				return
			}
			b := &w.mods.builder
			if w.menu != builderMenu || b.history.Revision() != 2 || b.preview.entry.View[0].Rows[0][1] != "In progress" || !e.Current() || w.confirm != nil || b.request.Prompt != "" {
				t.Fatal("repair must open unsaved local draft", w.menu, w.notice)
			}
		})
	}
}
