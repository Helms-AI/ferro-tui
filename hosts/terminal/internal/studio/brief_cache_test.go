package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftBriefRepaintCost(t *testing.T) {
	m, err := mod.TextWorkflow("Review", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	m.ReviewQuestion = "Check the final tests?"
	var v draftPreview
	screen := composerScreen(t, 48, 14)
	p := painter{screen, defaults().palette(), 48, 14}
	area := rect{0, 0, 48, 14}
	cost := func(n int) float64 {
		m.Template = "**Owner** {owner}\n\n" + strings.Repeat("- Verify the release checklist.\n", n)
		v.update(m)
		if v.form == nil {
			t.Fatal("invalid draft")
		}
		v.draw(p, area, true)
		return testing.AllocsPerRun(5, func() { v.draw(p, area, true) })
	}
	small, large := cost(30), cost(220)
	if large > small+32 {
		t.Fatalf("unchanged offscreen rows grew repaint allocations: %.0f -> %.0f", small, large)
	}
}
