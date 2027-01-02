package studio

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowPickerDisplayMatchesList(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	for i := range 10 {
		prompt := fmt.Sprintf("检查 %d  %s\nRésumé é %d", i, strings.Repeat("工場 👩‍💻 é ", 16), i)
		w.history = append(w.history, turn{who: "You", body: prompt}, turn{who: "Codex", body: "Done"})
	}
	w.draft.set(reuseConversation)
	w.submit()
	actual := composerScreen(t, 40, 14)
	expected := composerScreen(t, 40, 14)
	check := func(choice int, marked bool) {
		t.Helper()
		w.paint(actual)
		rows := w.options()
		if w.menu != workflowMenu || len(rows) != 10 {
			t.Fatal("missing workflow choices")
		}
		if w.choice != choice || strings.HasPrefix(rows[choice].label, "[x] ") != marked {
			t.Fatalf("expected choice %d, marked %v", choice, marked)
		}
		cols, lines := actual.Size()
		expected.SetSize(cols, lines)
		p := painter{expected, w.prefs.palette(), cols, lines}
		expected.Fill(' ', style(p.Text, p.Canvas, false))
		r := w.menuBox(p)
		r.y += 4
		r.h -= 4
		p.list(r, rows, w.choice, true)
		expected.Show()
		for y := r.y; y < r.y+min(len(rows), r.h); y++ {
			for x := r.x; x < r.x+r.w; x++ {
				got, gm, gs, gw := actual.GetContent(x, y)
				want, wm, ws, ww := expected.GetContent(x, y)
				if got != want || !slices.Equal(gm, wm) || gs != ws || gw != ww {
					t.Fatalf("%dx%d choice %d cell (%d,%d) got %q %v %v width %d, want %q %v %v width %d", cols, lines, w.choice, x, y, got, gm, gs, gw, want, wm, ws, ww)
				}
			}
		}
	}
	check(0, false)
	typeText(w, " ")
	check(0, true)
	for range 7 {
		keyboard(w, tcell.KeyDown)
	}
	check(7, false)
	typeText(w, " ")
	check(7, true)
	actual.SetSize(120, 32)
	check(7, true)
	keyboard(w, tcell.KeyUp)
	typeText(w, " ")
	check(6, true)
	actual.SetSize(40, 14)
	check(6, true)
}
