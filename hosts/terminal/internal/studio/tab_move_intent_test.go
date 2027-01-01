package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRequestedTabMove(t *testing.T) {
	for _, tc := range []struct {
		text, title string
		position    mod.TabPosition
	}{
		{"Move tab Agent monitor first", "Agent monitor", mod.TabFirst},
		{`Move tab "Review" to the right`, "Review", mod.TabRight},
		{"Move tab QA to last", "QA", mod.TabLast},
		{"Please move tab Déploiement left.", "Déploiement", mod.TabLeft},
		{`MOVE TAB "Build and Test" TO THE FIRST`, "Build and Test", mod.TabFirst},
		{"Move this tab left", "", mod.TabLeft},
		{" Please move this tab to the right. ", "", mod.TabRight},
		{"Move this tab last", "", mod.TabLast},
	} {
		title, position, matched, err := requestedTabMove(tc.text)
		if !matched || err != nil || title != tc.title || position != tc.position {
			t.Errorf("%q returned %q %v %t %v", tc.text, title, position, matched, err)
		}
	}
}

func TestRequestedTabMoveCorrection(t *testing.T) {
	for _, text := range []string{
		"Move tab", "Move this tab", "Move tab left", "Move tab to the right", "Move tab Private", "Move tab Private after Foo", "Move tab Private right then save",
		"Move tab Private and Other left", "Move this tab Private left", "Move tab Private\nleft", "Move tab Private left or right",
		`Move tab "Private left`, `Move tab "  " first`, "Move tab " + strings.Repeat("é", 41) + " last",
	} {
		if title, _, matched, err := requestedTabMove(text); !matched || title != "" || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing safe correction for %q", text)
		}
	}
	for _, text := range []string{"Move Chat to the right", "Move the panel first", "Move tabs left", "Move table rows", "Add Team as a tab", "How do I move tab Review right?"} {
		if title, _, matched, err := requestedTabMove(text); matched || title != "" || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
