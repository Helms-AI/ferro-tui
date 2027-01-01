package mod

import "fmt"

// WorkflowDashboard builds a local preview containing only ordered workflow
// references. The host resolves each target when the link is opened.
func WorkflowDashboard(ids []string) (Manifest, error) {
	return navigationDashboard(ids, "Workflow dashboard", "workflow")
}

// DashboardLauncher builds an ordered preview of local dashboard links.
// Each destination is resolved by the host when opened.
func DashboardLauncher(ids []string) (Manifest, error) {
	return navigationDashboard(ids, "Dashboard launcher", "dashboard")
}

func navigationDashboard(ids []string, title, kind string) (Manifest, error) {
	if len(ids) == 0 || len(ids) > dashboardSize {
		return Manifest{}, fmt.Errorf("Choose 1 to %d %ss", dashboardSize, kind)
	}
	seen := make(map[string]bool, len(ids))
	view := make([]Component, len(ids))
	for i, id := range ids {
		if !validID.MatchString(id) || seen[id] {
			return Manifest{}, fmt.Errorf("Choose distinct, valid %s IDs", kind)
		}
		seen[id] = true
		view[i] = Component{Kind: dashboardNavigate, Value: kind + ":" + id}
	}
	return Dashboard(title, view)
}
