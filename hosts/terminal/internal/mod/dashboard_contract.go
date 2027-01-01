package mod

import "slices"

const (
	dashboardVersion         = 2
	dashboardDepth           = 6
	dashboardSize            = 64
	dashboardReferenceLimit  = 4
	dashboardProjectionLimit = 3

	dashboardGroup      = "group"
	dashboardTabs       = "tabs"
	dashboardText       = "text"
	dashboardMetric     = "metric"
	dashboardList       = "list"
	dashboardTable      = "table"
	dashboardButton     = "button"
	dashboardNavigate   = "navigate"
	dashboardMetricsRef = "metrics"

	dashboardCheck = "check"
	dashboardTest  = "test"
	dashboardBuild = "build"
)

var dashboardKinds = []string{dashboardGroup, dashboardTabs, dashboardText, dashboardMetric, dashboardList, dashboardTable, dashboardButton, dashboardNavigate, dashboardMetricsRef}

// DashboardContract describes the host vocabulary for declarative dashboards.
type DashboardContract struct {
	SchemaVersion       int      `json:"schema_version"`
	Components          []string `json:"components"`
	Bindings            []string `json:"bindings"`
	Actions             []string `json:"actions"`
	Destinations        []string `json:"destinations"`
	MaxDepth            int      `json:"max_depth"`
	MaxComponents       int      `json:"max_components"`
	MaxMetricReferences int      `json:"max_metric_references"`
	MaxProjectedMetrics int      `json:"max_projected_metrics"`
}

// DashboardCapabilities returns an independent snapshot without inspecting user data.
func DashboardCapabilities() DashboardContract {
	bindings := make([]string, len(dashboardMetrics))
	for i, m := range dashboardMetrics {
		bindings[i] = string(m.ID)
	}
	return DashboardContract{
		SchemaVersion: dashboardVersion, MaxDepth: dashboardDepth, MaxComponents: dashboardSize,
		MaxMetricReferences: dashboardReferenceLimit, MaxProjectedMetrics: dashboardProjectionLimit,
		Components:   slices.Clone(dashboardKinds),
		Destinations: DashboardDestinations(),
		Bindings:     bindings,
		Actions:      []string{dashboardCheck, dashboardTest, dashboardBuild},
	}
}
