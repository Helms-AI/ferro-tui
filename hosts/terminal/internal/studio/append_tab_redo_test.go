package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestAppendTabRedo(t *testing.T) {
	for _, mode := range []string{"stay on third", "return to second"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set("Build a Git dashboard")
			keyboard(w, tcell.KeyEnter)
			keyboard(w, tcell.KeyTab)
			b := &w.mods.builder
			screen := composerScreen(t, 140, 32)
			check := func(count int, content string) {
				t.Helper()
				w.paint(screen)
				if w.menu != builderMenu || len(rootTabs(b.preview.entry.Manifest)) != count || !strings.Contains(screenText(screen), content) {
					t.Fatalf("expected %d tabs showing %q\n%s", count, content, screenText(screen))
				}
			}
			typeText(w, "Add Agent monitor as a tab")
			keyboard(w, tcell.KeyEnter)
			check(2, "Agent requests")
			typeText(w, "Add Test monitor as a tab")
			keyboard(w, tcell.KeyEnter)
			check(3, "Open Runs")
			want := "Open Runs"
			if mode == "return to second" {
				keyboard(w, tcell.KeyTab)
				keyboard(w, tcell.KeyLeft)
				want = "Agent requests"
				check(3, want)
				keyboard(w, tcell.KeyTab)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if len(rootTabs(b.preview.entry.Manifest)) != 2 {
				t.Fatal("undo did not remove appended tab")
			}
			w.paint(screen)
			keyboard(w, tcell.KeyCtrlY)
			check(3, want)
			if w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil || len(w.runs.latest) != 0 || len(w.history) != 0 {
				t.Fatal("tab edit dispatched work")
			}
		})
	}
}
