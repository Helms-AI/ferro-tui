package mod

import "errors"

// DashboardStarterCatalog describes the dashboard templates bundled with this host.
type DashboardStarterCatalog struct {
	Version         int                `json:"version"`
	DashboardSchema int                `json:"dashboard_schema"`
	Starters        []DashboardStarter `json:"starters"`
}

// DashboardStarter identifies a bundled design and its local Chat preview.
type DashboardStarter struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Prompt          string `json:"prompt"`
	SuppliesMetrics bool   `json:"supplies_metrics"`
}

// Keep published IDs stable across changes to display titles and menu order.
var dashboardStarterIDs = map[string]string{
	"Project Pulse":      "project-pulse",
	"Tool Readiness":     "tool-readiness",
	"Quality Checks":     "quality-checks",
	"Git dashboard":      "git-dashboard",
	"Agent monitor":      "agent-monitor",
	"Mod health":         "mod-health",
	"Test monitor":       "test-monitor",
	"Project board":      "project-board",
	"Project explorer":   "project-explorer",
	"Workspace launcher": "workspace-launcher",
}

// DashboardStarters returns an independent catalog in bundled template order.
func DashboardStarters() (DashboardStarterCatalog, error) {
	templates, err := DashboardTemplates()
	if err != nil {
		return DashboardStarterCatalog{}, err
	}
	catalog := DashboardStarterCatalog{Version: 1, DashboardSchema: dashboardVersion, Starters: make([]DashboardStarter, len(templates))}
	for i, m := range templates {
		id, ok := dashboardStarterIDs[m.Title]
		if !ok {
			return DashboardStarterCatalog{}, errors.New("Missing bundled dashboard starter ID")
		}
		catalog.Starters[i] = DashboardStarter{
			ID: id, Title: m.Title, Prompt: "Preview dashboard template " + m.Title,
			SuppliesMetrics: len(m.ProjectedMetrics()) > 0,
		}
	}
	return catalog, nil
}
