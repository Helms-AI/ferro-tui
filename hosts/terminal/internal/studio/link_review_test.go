package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestLinkReviewDescribesHostSurface(t *testing.T) {
	board, err := mod.Dashboard("Actions", []mod.Component{
		{Kind: "navigate", Value: "themes.preview"},
		{Kind: "navigate", Value: "agents.ask"},
		{Kind: "navigate", Value: "tables.local"},
	})
	if err != nil {
		t.Fatal(err)
	}
	lines := (dependencyReview{}).dashboardReviewDetails(board)
	for _, want := range []string{"Opens · Theme picker", "Opens · Agent question editor", "Opens · Table search"} {
		if !slices.Contains(lines, want) {
			t.Errorf("missing %s in %q", want, lines)
		}
	}
}
