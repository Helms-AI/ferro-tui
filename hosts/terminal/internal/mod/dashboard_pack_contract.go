package mod

// DashboardPackContract describes portable dashboard imports and the default export format.
type DashboardPackContract struct {
	PackVersion       int    `json:"pack_version"`
	DashboardSchema   int    `json:"dashboard_schema"`
	MaxBytes          int    `json:"max_bytes"`
	LegacyArrayImport bool   `json:"legacy_array_import"`
	DefaultExport     string `json:"default_export"`
}

// DashboardPackCapabilities reports host limits without opening a file or catalog.
func DashboardPackCapabilities() DashboardPackContract {
	return DashboardPackContract{
		PackVersion:       templatePackVersion,
		DashboardSchema:   dashboardVersion,
		MaxBytes:          sourceLimit,
		LegacyArrayImport: true,
		DefaultExport:     "array",
	}
}
