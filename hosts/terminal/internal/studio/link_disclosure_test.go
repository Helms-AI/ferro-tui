package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDiscloseSingleLinkWithoutClipping(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:brief"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, _ := revisionFixture(t, m)
	if !w.openRevision(*w.modNamed("desk"), nil) {
		t.Fatal(w.notice)
	}
	typeText(w, "Make this more useful")
	keyboard(w, tcell.KeyEnter)
	if w.mods.builder.stage != builderReview {
		t.Fatal(w.notice)
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	body := screenText(s)
	if !strings.Contains(body, "1 linked Mod ID · workflow:brief") || !strings.Contains(body, "Design a declarative") {
		t.Fatal(body)
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Add the file count")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Remove the link to workflow brief")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Make this more useful")
	keyboard(w, tcell.KeyEnter)
	w.paint(s)
	if w.mods.builder.stage != builderReview || strings.Contains(screenText(s), "linked Mod ID") || strings.Contains(w.mods.builder.request.Prompt, "workflow:brief") {
		t.Fatal("stale reference", w.notice)
	}
}
