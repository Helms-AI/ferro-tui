package mod

// PaneContract describes the replaceable presentation slots in host order.
type PaneContract struct {
	Version int        `json:"version"`
	Slots   []PaneSlot `json:"slots"`
}

// PaneSlot pairs a stable settings ID with its user-facing label and supported schemas.
type PaneSlot struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	DashboardSchema int    `json:"dashboard_schema"`
	FormSchema      int    `json:"form_schema,omitempty"`
}

// Accepts checks schema compatibility only. The host still verifies the
// registration, provider and render-only form restrictions.
func (s PaneSlot) Accepts(version int) bool {
	return version > 0 && (version == s.DashboardSchema || version == s.FormSchema)
}

// PaneCapabilities returns an independent snapshot without reading local settings.
func PaneCapabilities() PaneContract {
	return PaneContract{Version: 1, Slots: []PaneSlot{
		{ID: "tools", Label: "Tools", DashboardSchema: dashboardVersion},
		{ID: "output", Label: "Output", DashboardSchema: dashboardVersion},
		{ID: "panel", Label: "Dashboard", DashboardSchema: dashboardVersion},
		{ID: "files", Label: "Project", DashboardSchema: dashboardVersion},
		{ID: "source", Label: "Source", DashboardSchema: dashboardVersion},
		{ID: "chat", Label: "Chat", DashboardSchema: dashboardVersion},
		{ID: "agent", Label: "Comparison", DashboardSchema: dashboardVersion},
		{ID: "status", Label: "Status", DashboardSchema: dashboardVersion, FormSchema: formVersion},
		{ID: "review", Label: "Review", DashboardSchema: dashboardVersion},
	}}
}
