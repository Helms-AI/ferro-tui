package studio

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestSaveReviewJSONPaging(t *testing.T) {
	sizes := []struct{ height, bodyY, visible int }{{14, 4, 7}, {32, 9, 20}}
	for i, size := range sizes {
		t.Run(fmt.Sprintf("40x%d", size.height), func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			var view []mod.Component
			for i := 0; i < 30; i++ {
				view = append(view, mod.Component{Kind: "text", Value: fmt.Sprintf("Review item %d", i)})
			}
			m, err := mod.Dashboard("Review desk", view)
			if err != nil || !w.previewDashboardTemplate(m) {
				t.Fatal(err, w.notice)
			}
			keyboard(w, tcell.KeyCtrlS)
			keyboard(w, tcell.KeyTab)
			if w.menu != wizardMenu || !w.mods.wizard.showJSON {
				t.Fatal("expected JSON review", w.menu, w.notice)
			}
			raw, err := json.MarshalIndent(w.mods.wizard.manifest(), "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			rows := wrap(string(raw), 32)
			screen := composerScreen(t, 40, size.height)
			check := func(top int) {
				t.Helper()
				w.paint(screen)
				lines := strings.Split(screenText(screen), "\n")
				for i, want := range rows[top : top+size.visible] {
					if got := strings.TrimRight(lines[size.bodyY+i], " ┃"); got != "    "+want || w.scroll != top {
						t.Fatalf("at height %d expected JSON page starting at row %d, got %d; row %d: %q, want %q", size.height, top+1, w.scroll+1, i+1, got, want)
					}
				}
			}
			check(0)
			step := size.visible - 1
			keyboard(w, tcell.KeyPgDn)
			check(step)
			keyboard(w, tcell.KeyPgUp)
			check(0)
			keyboard(w, tcell.KeyPgDn)
			size = sizes[1-i]
			screen.SetSize(40, size.height)
			check(step)
			next := size.visible - 1
			keyboard(w, tcell.KeyPgDn)
			check(step + next)
			keyboard(w, tcell.KeyPgUp)
			check(step)
		})
	}
}
