package studio

import (
	"strconv"
	"strings"
	"testing"
)

func TestWorkflowPickerRedrawCost(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	s := composerScreen(t, 40, 14)
	p := painter{s, defaults().palette(), 40, 14}
	cost := func(length int) float64 {
		w.menuAt("")
		w.history = nil
		for i := 0; i < 9; i++ {
			text := strings.Repeat("a", length) + strconv.Itoa(i)
			w.history = append(w.history, turn{who: "You", body: text}, turn{who: "Codex", body: "Reply"})
		}
		w.draft.set(reuseConversation)
		w.submit()
		if w.menu != workflowMenu || len(w.options()) != 9 {
			t.Fatal("picker did not open")
		}
		return testing.AllocsPerRun(5, func() { w.drawMenu(p) })
	}
	short, long := cost(27), cost(8000)
	if long > short+10 {
		t.Fatalf("hidden prompt text adds allocations to redraw: %.0f short, %.0f long", short, long)
	}
}
