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
