package mod

import "slices"

const (
	dashboardVersion = 2
	dashboardDepth   = 6
	dashboardSize    = 64

	dashboardGroup    = "group"
	dashboardTabs     = "tabs"
	dashboardText     = "text"
	dashboardMetric   = "metric"
	dashboardList     = "list"
	dashboardTable    = "table"
	dashboardButton   = "button"
	dashboardNavigate = "navigate"

	dashboardCheck = "check"
	dashboardTest  = "test"
	dashboardBuild = "build"
)

var dashboardKinds = []string{dashboardGroup, dashboardTabs, dashboardText, dashboardMetric, dashboardList, dashboardTable, dashboardButton, dashboardNavigate}

// DashboardContract describes the host vocabulary for declarative dashboards.
type DashboardContract struct {
	SchemaVersion int      `json:"schema_version"`
	Components    []string `json:"components"`
	Bindings      []string `json:"bindings"`
	Actions       []string `json:"actions"`
	Destinations  []string `json:"destinations"`
	MaxDepth      int      `json:"max_depth"`
	MaxComponents int      `json:"max_components"`
}

// DashboardCapabilities returns an independent snapshot without inspecting user data.
func DashboardCapabilities() DashboardContract {
	bindings := make([]string, len(dashboardMetrics))
	for i, m := range dashboardMetrics {
		bindings[i] = string(m.ID)
	}
	destinations := make([]string, len(dashboardDestinations))
	for i, dest := range dashboardDestinations {
		destinations[i] = string(dest.ID)
	}
	return DashboardContract{
		SchemaVersion: dashboardVersion, MaxDepth: dashboardDepth, MaxComponents: dashboardSize,
		Components:   slices.Clone(dashboardKinds),
		Destinations: destinations,
		Bindings:     bindings,
		Actions:      []string{dashboardCheck, dashboardTest, dashboardBuild},
	}
}
