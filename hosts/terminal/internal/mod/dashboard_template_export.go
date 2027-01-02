package mod

import (
	"encoding/json"
	"errors"
)

// ExportDashboardTemplate writes the legacy one-item array.
func (e Entry) ExportDashboardTemplate(path string) error {
	return DashboardSelection{e}.exportDashboard(path, false)
}

// ExportDashboardPack writes one dashboard in the versioned pack format.
func (e Entry) ExportDashboardPack(path string) error {
	return DashboardSelection{e}.ExportDashboardPack(path)
}

// DashboardSelection holds registered dashboards in export order.
type DashboardSelection []Entry

// ExportDashboardPack publishes one to 64 verified designs in a single new file.
func (selection DashboardSelection) ExportDashboardPack(path string) error {
	return selection.exportDashboard(path, true)
}

func (selection DashboardSelection) exportDashboard(path string, versioned bool) error {
	raw, err := selection.encodeDashboard(versioned)
	if err != nil {
		return err
	}
	destination, err := DashboardExportPath(path)
	if err != nil {
		return err
	}

	return publishTemplate(destination, raw)
}

// ValidatePack checks export limits against current sources before path entry.
func (selection DashboardSelection) ValidatePack() error {
	_, err := selection.encodeDashboard(true)
	return err
}

func (selection DashboardSelection) encodeDashboard(versioned bool) ([]byte, error) {
	if len(selection) == 0 || len(selection) > 64 {
		return nil, errors.New("Choose 1 to 64 dashboards")
	}
	pack := make(dashboardTemplateSet, 0, len(selection))
	titles := make(map[string]bool, len(selection))
	for _, e := range selection {
		if e.CLI || e.Disabled || e.Problem != "" || e.SchemaVersion != dashboardVersion {
			return nil, errors.New("Choose an enabled dashboard")
		}
		current, _, err := e.checkedRoute("offline", false)
		if err != nil || current.CLI || current.ID != e.ID || current.SchemaVersion != dashboardVersion {
			return nil, errors.New("Dashboard changed · reopen before exporting")
		}
		key := dashboardTitleKey(current.Title)
		if titles[key] {
			return nil, errors.New("Choose dashboards with distinct titles")
		}
		titles[key] = true
		pack = append(pack, dashboardTemplate{Title: current.Title, View: current.View})
	}
	var raw []byte
	var err error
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
		return nil, errors.New("Cannot encode this dashboard")
	}
	raw = append(raw, '\n')
	if _, err := decodeDashboardTemplates(raw); err != nil {
		return nil, errors.New("Expected a valid dashboard template up to 16 KiB")
	}
	return raw, nil
}

// DashboardExportPath uses the same destination policy as workflow templates.
func DashboardExportPath(path string) (string, error) {
	return TemplateExportPath(path)
}
