package mod

import "slices"

const (
	dashboardVersion         = 2
	dashboardMaxRows         = 32
	workflowPrefix           = "workflow:"
	dashboardPrefix          = "dashboard:"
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

// DashboardReference describes a local target accepted by a dashboard component.
type DashboardReference struct {
	Component    string `json:"component"`
	Prefix       string `json:"prefix"`
	TargetSchema int    `json:"target_schema"`
	RenderOnly   bool   `json:"render_only"`
	MaxHops      int    `json:"max_hops,omitempty"`
}

// DashboardContract describes the host vocabulary for declarative dashboards.
type DashboardContract struct {
	SchemaVersion       int                  `json:"schema_version"`
	Components          []string             `json:"components"`
	Bindings            []string             `json:"bindings"`
	Actions             []string             `json:"actions"`
	Destinations        []string             `json:"destinations"`
	References          []DashboardReference `json:"references"`
	MaxDepth            int                  `json:"max_depth"`
	MaxComponents       int                  `json:"max_components"`
	MaxMetricReferences int                  `json:"max_metric_references"`
	MaxProjectedMetrics int                  `json:"max_projected_metrics"`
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
		References: []DashboardReference{
			{Component: dashboardNavigate, Prefix: workflowPrefix, TargetSchema: formVersion, RenderOnly: true},
			{Component: dashboardNavigate, Prefix: dashboardPrefix, TargetSchema: dashboardVersion},
			{Component: dashboardMetricsRef, Prefix: dashboardPrefix, TargetSchema: dashboardVersion, MaxHops: 1},
		},
		Bindings: bindings,
		Actions:  []string{dashboardCheck, dashboardTest, dashboardBuild},
	}
}
