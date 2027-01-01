package studio

import (
	"strings"
	"testing"
)

func TestBuilderTypingCostIndependentOfHiddenTurns(t *testing.T) {
	w := fixture(t)
	s := composerScreen(t, 40, 14)
	p := painter{s, defaults().palette(), 40, 14}
	b := &w.mods.builder
	old := designTurn{strings.Repeat("Project 🐈 ", 330), "Preview updated"}
	b.turns = []designTurn{old}
	render := func() { w.drawBuilder(p) }
	short := testing.AllocsPerRun(4, render)
	for i := 1; i < 20; i++ {
		b.turns = append([]designTurn{old}, b.turns...)
	}
	long := testing.AllocsPerRun(4, render)
	if long > short+10 {
		t.Fatalf("hidden history adds allocations per paint: %.0f short, %.0f long", short, long)
	}
}
