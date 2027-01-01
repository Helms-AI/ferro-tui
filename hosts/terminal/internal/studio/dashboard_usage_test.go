package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardsUsing(t *testing.T) {
	w := sharedMetricHealthFixture(t)
	m, err := mod.Dashboard("Links", []mod.Component{{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: "First", Children: []mod.Component{{Kind: "navigate", Value: "runs.menu"}}},
		{Kind: "group", Label: "Hidden", Children: []mod.Component{{Kind: "navigate", Value: "workflow:missing"}, {Kind: "navigate", Value: "workflow:missing"}, {Kind: "navigate", Value: "dashboard:missing"}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "alpha", "Links"
	w.mods.entries = append(w.mods.entries, mod.Entry{Manifest: m, Path: "private/alpha", Digest: "digest-alpha"})
	alpha := libraryRef{"Links", "alpha", "private/alpha", "digest-alpha"}
	want := []libraryRef{
		{"mixed", "mixed", "private/mixed", "digest-mixed"},
		{"missing-only", "missing-only", "private/missing-only", "digest-missing-only"},
		{"both", "both", "private/both", "digest-both"}, alpha,
	}
	if got := w.dashboardsUsing("dashboard:missing"); !slices.Equal(got, want) {
		t.Errorf("dashboard references = %v", got)
	}
	if got := w.dashboardsUsing("workflow:missing"); !slices.Equal(got, []libraryRef{alpha}) {
		t.Errorf("workflow references = %v", got)
	}
	if got := w.dashboardsUsing("runs.menu"); len(got) != 0 {
		t.Error("included built-in destination")
	}
}

func TestDashboardsUsingEligibility(t *testing.T) {
	w := sharedMetricHealthFixture(t)
	w.modNamed("mixed").Disabled = true
	duplicate := *w.modNamed("missing-only")
	duplicate.Path = "other"
	w.mods.entries = append(w.mods.entries, duplicate)
	collision := *w.modNamed("both")
	collision.ID = "other-source"
	w.mods.entries = append(w.mods.entries, collision)
	if got := w.dashboardsUsing("dashboard:missing"); len(got) != 0 {
		t.Fatal("included disabled or ambiguous sources", got)
	}
	w.mods.entries = slices.Clone(w.mods.entries[:len(w.mods.entries)-2])
	w.agents = []agent.Provider{{ID: "codex"}}
	w.prefs.Agent = "codex"
	e := w.modNamed("both")
	e.Bindings = []mod.Binding{{Provider: "codex"}}
	if got := w.dashboardsUsing("dashboard:missing"); len(got) != 1 || !got[0].matches(e) {
		t.Fatal("expected only provider-compatible references after refresh", got)
	}
}
