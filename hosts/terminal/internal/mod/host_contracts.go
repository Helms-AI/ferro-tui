package mod

import "slices"

// ContractCatalog describes the Mod contracts provided by this host.
type ContractCatalog struct {
	Version          int                      `json:"version"`
	Themes           ThemeContract            `json:"themes"`
	Dashboard        DashboardContract        `json:"dashboard"`
	Form             FormContract             `json:"form"`
	Tasks            TaskContract             `json:"tasks"`
	Panes            PaneContract             `json:"panes"`
	DashboardPack    DashboardPackContract    `json:"dashboard_pack"`
	WorkflowTemplate WorkflowTemplateContract `json:"workflow_template"`
	Metrics          []MetricDescriptor       `json:"metrics"`
}

// HostContracts returns an independent snapshot without reading local data.
func HostContracts() ContractCatalog {
	return ContractCatalog{
		Version:          1,
		Themes:           ThemeCapabilities(),
		Dashboard:        DashboardCapabilities(),
		Form:             FormCapabilities(),
		Tasks:            TaskCapabilities(),
		Panes:            PaneCapabilities(),
		DashboardPack:    DashboardPackCapabilities(),
		WorkflowTemplate: WorkflowTemplateCapabilities(),
		Metrics:          slices.Clone(dashboardMetrics[:]),
	}
}
