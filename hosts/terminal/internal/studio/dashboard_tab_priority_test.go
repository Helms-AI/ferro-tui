package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"strings"
	"testing"
)

func TestDashboardCompactTabPrioritizesTitle(t *testing.T) {
	var groups []mod.Component
	for _, label := range []string{"Agent monitor", "Git dashboard", "Tool Readiness"} {
		groups = append(groups, mod.Component{Kind: "group", Label: label, Children: []mod.Component{{Kind: "text", Value: "Tasks"}}})
	}
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "tabs", Children: groups}}}}
	var d dashboardView
	if screen := dashboardScreen(t, &d, &workspace{}, e, 21, 4, false); !strings.Contains(screen, "Agent monitor") {
		t.Fatal(screen)
	}
}
