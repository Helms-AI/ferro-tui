package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardNavigationPrompt(t *testing.T) {
	saved, err := decodeDashboardDesign(requestPulseDesign)
	if err != nil {
		t.Fatal(err)
	}
	for _, current := range []*mod.Manifest{nil, &saved} {
		prompt, err := dashboardPrompt("Show paused Mods", current)
		if err != nil {
			t.Fatal(err)
		}
		for _, rule := range []string{
			`{"kind":"navigate","value":"mods.paused"}`,
			`{"kind":"navigate","value":"dashboards.saved"}`,
			`{"kind":"navigate","value":"agents.menu"}`,
			`{"kind":"navigate","value":"workflows.saved"}`,
			"local host navigation only",
			"No labels, paths, or commands",
		} {
			if !strings.Contains(prompt, rule) {
				t.Errorf("navigation instructions missing %q", rule)
			}
		}
		if strings.Contains(prompt, "Each component requires kind and may have a label") {
			t.Error("generic label permission conflicts with navigation")
		}
	}
}

func TestDashboardNavigationPromptUsesContract(t *testing.T) {
	contract := mod.DashboardCapabilities()
	contract.Destinations = []string{"views.sample"}
	prompt := dashboardDesignInstructions(contract)
	if !strings.Contains(prompt, `{"kind":"navigate","value":"views.sample"}`) || strings.Contains(prompt, `"value":"mods.paused"`) || strings.Contains(prompt, `"value":"dashboards.saved"`) || strings.Contains(prompt, `"value":"workflows.saved"`) {
		t.Fatal("navigation options must come from the supplied contract, independent of metric bindings")
	}
}

func TestDashboardSharedMetricsPrompt(t *testing.T) {
	prompt, err := dashboardPrompt("Create an overview", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{`{"kind":"metrics","value":"dashboard:pulse"}`, "at most 4", "first 3 distinct host metrics", "layout order", "one hop", "no actions, content or custom labels", "Preview does not resolve", "only IDs supplied"} {
		if !strings.Contains(prompt, phrase) {
			t.Errorf("missing %q", phrase)
		}
	}
	if strings.Contains(prompt, "All kinds except navigate may have") {
		t.Error("conflicting generic label rule")
	}
}

func TestDashboardSharedMetricsContract(t *testing.T) {
	c := mod.DashboardCapabilities()
	c.MaxMetricReferences, c.MaxProjectedMetrics = 6, 5
	prompt := dashboardDesignInstructions(c)
	if !strings.Contains(prompt, "at most 6 references") || !strings.Contains(prompt, "first 5 distinct host metrics") {
		t.Error("metrics guidance ignored the supplied dashboard contract")
	}
}

func TestDashboardSharedMetricsRefinement(t *testing.T) {
	m, err := mod.Dashboard("Overview", []mod.Component{{Kind: "metrics", Value: "dashboard:declared-source"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "private-overview", "Private overview"
	prompt, err := dashboardPrompt("Adjust the layout", &m)
	if err != nil || !strings.Contains(prompt, "dashboard:declared-source") || strings.Contains(prompt, m.ID) || strings.Contains(prompt, m.Name) {
		t.Fatal("refinement should include the declared source without local registration metadata", err)
	}
}
