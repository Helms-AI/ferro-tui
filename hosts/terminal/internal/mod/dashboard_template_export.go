package mod

import (
	"encoding/json"
	"errors"
)

// ExportDashboardTemplate writes the legacy one-item array.
func (e Entry) ExportDashboardTemplate(path string) error {
	return e.exportDashboard(path, false)
}

// ExportDashboardPack writes one dashboard in the versioned pack format.
func (e Entry) ExportDashboardPack(path string) error {
	return e.exportDashboard(path, true)
}

// Export only the verified design, excluding registration and permission data.
func (e Entry) exportDashboard(path string, versioned bool) error {
	if e.CLI || e.Disabled || e.Problem != "" || e.SchemaVersion != dashboardVersion {
		return errors.New("Choose an enabled dashboard")
	}
	current, _, err := e.checkedRoute("offline", false)
	if err != nil || current.CLI || current.ID != e.ID || current.SchemaVersion != dashboardVersion {
		return errors.New("Dashboard changed · reopen before exporting")
	}
	destination, err := DashboardExportPath(path)
	if err != nil {
		return err
	}
	pack := dashboardTemplateSet{{Title: current.Title, View: current.View}}
	var raw []byte
	if versioned {
		raw, err = json.Marshal(dashboardTemplatePack{
			PackVersion:     templatePackVersion,
			DashboardSchema: dashboardVersion,
			Templates:       pack,
		})
	} else {
		raw, err = json.Marshal(pack)
	}
	if err != nil {
		return errors.New("Cannot encode this dashboard")
	}
	raw = append(raw, '\n')
	if _, err := decodeDashboardTemplates(raw); err != nil {
		return errors.New("Expected a valid dashboard template up to 16 KiB")
	}
	return publishTemplate(destination, raw)
}

// DashboardExportPath uses the same destination policy as workflow templates.
func DashboardExportPath(path string) (string, error) {
	return TemplateExportPath(path)
}
