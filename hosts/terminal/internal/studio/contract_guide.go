package studio

import (
	"fmt"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const contractGuide = "Mod contracts"
const contractCommand = "/mod contracts"

func (w *workspace) contractRequest(text string) bool {
	text = strings.TrimSpace(text)
	if text == contractCommand {
		return w.modByName("contracts") == nil
	}
	switch strings.TrimRight(strings.TrimPrefix(strings.ToLower(text), "please "), "?.!") {
	case "show mod contracts", "show me mod contracts", "what can i build with mods":
		return true
	}
	return false
}

func contractItems() []modGuideItem {
	c := mod.HostContracts()
	return []modGuideItem{
		{"Dashboards", fmt.Sprintf("Schema %d", c.Dashboard.SchemaVersion), "What can dashboard Mods do?"},
		{"Forms", fmt.Sprintf("Schema %d", c.Form.SchemaVersion), "What can form Mods do?"},
		{"Tasks", fmt.Sprintf("v%d · %d views", c.Tasks.Version, len(c.Tasks.Views)), "Show project boards"},
		{"Panes", fmt.Sprintf("v%d · %d slots", c.Panes.Version, len(c.Panes.Slots)), "Which panes can I customize?"},
		{"Dashboard packs", fmt.Sprintf("v%d", c.DashboardPack.PackVersion), "Show dashboard templates"},
		{"Workflow templates", fmt.Sprintf("v%d", c.WorkflowTemplate.PackVersion), "Show my saved workflows"},
	}
}
