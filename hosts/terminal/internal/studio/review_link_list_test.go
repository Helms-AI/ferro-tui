package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewListsLinkTargetsBeforeRequest(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:brief"}, {Kind: "metrics", Value: "dashboard:delivery"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, e := revisionFixture(t, m)
	if !w.openRevision(e, nil) {
		t.Fatal(w.notice)
	}
	typeText(w, "Change the heading")
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	body := screenText(s)
	if !strings.Contains(body, "workflow:brief") || !strings.Contains(body, "dashboard:delivery") || !strings.Contains(body, "Full request") {
		t.Fatal(body)
	}
	prompt := w.mods.builder.request.Prompt
	if strings.Count(prompt, "workflow:brief") != 1 || strings.Count(prompt, "dashboard:delivery") != 1 || strings.Contains(prompt, "Full request") {
		t.Fatal("local summary entered request")
	}
}
