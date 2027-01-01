package mod_test

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestReferencesMod(t *testing.T) {
	root := orderedTabs()
	root.Children[1].Children = []mod.Component{
		{Kind: "navigate", Value: "workflow:report"},
		{Kind: "navigate", Value: "workflow:report"},
		{Kind: "metrics", Value: "dashboard:team"},
		{Kind: "navigate", Value: "dashboard:review"},
	}
	m := tabDraft(t, "Review", root)
	m.View = append(m.View,
		mod.Component{Kind: "metrics", Value: "workflow:invalid"},
		mod.Component{Kind: "navigate", Value: "dashboard:../bad"},
		mod.Component{Kind: "navigate", Value: "workflow:"},
		mod.Component{Kind: "navigate", Value: "runs.menu"},
		mod.Component{Kind: "text", Value: "dashboard:body"})
	refs := m.ReferencedMods()
	for _, target := range []mod.DestinationID{"workflow:report", "dashboard:team", "dashboard:review", "dashboard:report", "workflow:team", "workflow:invalid", "dashboard:../bad", "workflow:", "runs.menu", "dashboard:body", ""} {
		if got, want := m.ReferencesMod(target), slices.Contains(refs, target); got != want {
			t.Errorf("%q = %v, want %v", target, got, want)
		}
	}
}

func TestReferencesModBound(t *testing.T) {
	m := mod.Manifest{View: make([]mod.Component, mod.DashboardCapabilities().MaxComponents+1)}
	m.View[len(m.View)-1] = mod.Component{Kind: "navigate", Value: "dashboard:outside"}
	if m.ReferencesMod("dashboard:outside") {
		t.Fatal("inspected beyond component budget")
	}
}

func TestReferencesModAllocations(t *testing.T) {
	m := mod.Manifest{View: []mod.Component{{Kind: "navigate", Value: "workflow:review"}, {Kind: "metrics", Value: "dashboard:team"}}}
	for _, target := range []mod.DestinationID{"workflow:review", "dashboard:team", "dashboard:other"} {
		if n := testing.AllocsPerRun(100, func() { m.ReferencesMod(target) }); n != 0 {
			t.Errorf("%q allocated %v times", target, n)
		}
	}
}
