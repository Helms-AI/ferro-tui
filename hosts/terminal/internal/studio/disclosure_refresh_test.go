package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewFollowsDashboardContentUndo(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "metric", Binding: "run.test"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, e := revisionFixture(t, m)
	if !w.openRevision(e, nil) {
		t.Fatal(w.notice)
	}
	s := composerScreen(t, 40, 14)
	review := func(want string) {
		t.Helper()
		typeText(w, "Change the heading")
		keyboard(w, tcell.KeyEnter)
		w.paint(s)
		if !strings.Contains(screenText(s), want) || w.mods.builder.stage != builderReview {
			t.Fatalf("missing %q: %s", want, screenText(s))
		}
		keyboard(w, tcell.KeyEscape)
		keyboard(w, tcell.KeyCtrlU)
	}
	review("Includes layout and labels")
	w.mods.builder.instruction.set("Add a searchable table called Services\n| Area | State |\n| --- | --- |\n| UI | Done |")
	keyboard(w, tcell.KeyEnter)
	review("Includes table data")
	keyboard(w, tcell.KeyCtrlZ)
	review("Includes layout and labels")
}
