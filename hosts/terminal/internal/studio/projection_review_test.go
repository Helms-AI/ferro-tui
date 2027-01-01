package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestProjectionReview(t *testing.T) {
	w := sharedMetricHealthFixture(t)
	pulse := w.modNamed("pulse")
	pulse.View = append(pulse.View, mod.Component{Kind: "metric", Binding: "run.build", Label: "Private build"}, mod.Component{Kind: "metric", Binding: "run.test"})
	shared := func(id string) mod.Component { return mod.Component{Kind: "metrics", Value: "dashboard:" + id} }
	m, err := mod.Dashboard("Review", []mod.Component{{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: "First", Children: []mod.Component{{Kind: "navigate", Value: "dashboard:pulse"}, shared("second")}},
		{Kind: "group", Label: "Inactive", Children: []mod.Component{shared("pulse"), shared("second"), shared("missing")}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	review := w.reviewDependencies(m)
	if !slices.Equal(review.projections, []string{"second → Last test", "pulse → Last test, Last build"}) || !slices.Equal(review.warnings, []string{"Shared metrics · missing · Missing"}) {
		t.Fatalf("unexpected review %+v", review)
	}
	pulse.Disabled = true
	w.agents = []agent.Provider{{ID: "codex"}}
	w.prefs.Agent = "codex"
	review = w.reviewDependencies(m)
	if len(review.projections) != 0 || !slices.Equal(review.warnings, []string{"Dashboard · pulse · Disabled", "Shared metrics · second · Provider unavailable", "Shared metrics · pulse · Disabled", "Shared metrics · missing · Missing"}) {
		t.Fatalf("stale projections or wrong warnings %+v", review)
	}
}
