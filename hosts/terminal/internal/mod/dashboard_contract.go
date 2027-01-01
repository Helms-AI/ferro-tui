package mod

import "slices"

const (
	dashboardVersion = 2
	dashboardDepth   = 6
	dashboardSize    = 64

	dashboardGroup  = "group"
	dashboardTabs   = "tabs"
	dashboardText   = "text"
	dashboardMetric = "metric"
	dashboardList   = "list"
	dashboardTable  = "table"
	dashboardButton = "button"

	dashboardCheck = "check"
	dashboardTest  = "test"
	dashboardBuild = "build"
)

var dashboardKinds = []string{dashboardGroup, dashboardTabs, dashboardText, dashboardMetric, dashboardList, dashboardTable, dashboardButton}
var dashboardBindings = []string{"workspace.files", "tools.ready", "run.check", "run.test", "run.build"}

// DashboardContract describes the host vocabulary for declarative dashboards.
type DashboardContract struct {
	SchemaVersion int      `json:"schema_version"`
	Components    []string `json:"components"`
	Bindings      []string `json:"bindings"`
	Actions       []string `json:"actions"`
	MaxDepth      int      `json:"max_depth"`
	MaxComponents int      `json:"max_components"`
}

// DashboardCapabilities returns an independent snapshot without inspecting user data.
func DashboardCapabilities() DashboardContract {
	return DashboardContract{
		SchemaVersion: dashboardVersion, MaxDepth: dashboardDepth, MaxComponents: dashboardSize,
		Components: slices.Clone(dashboardKinds),
		Bindings:   slices.Clone(dashboardBindings),
		Actions:    []string{dashboardCheck, dashboardTest, dashboardBuild},
	}
}
