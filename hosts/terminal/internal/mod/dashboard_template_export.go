package mod

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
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
	if err := publish(destination, raw, ""); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New("File already exists · choose another name")
		}
		return errors.New("Cannot create template · check folder permissions")
	}
	return nil
}

// DashboardExportPath resolves a template destination for review. Only
// create-only publication decides whether the filename is still available.
func DashboardExportPath(path string) (string, error) {
	if path == "" || !safe(path, 4096) || path[len(path)-1] == filepath.Separator {
		return "", errors.New("Choose a new .json file")
	}
	name := filepath.Base(path)
	lower := strings.ToLower(name)
	if !strings.HasSuffix(lower, ".json") || strings.TrimSpace(strings.TrimSuffix(lower, ".json")) == "" ||
		lower == manifestName || lower == "mods.json" || strings.HasSuffix(lower, cliSuffix) || strings.HasSuffix(lower, pluginSuffix) {
		return "", errors.New("Choose a new .json file · Mod filenames are reserved")
	}
	dir, err := folder(filepath.Dir(path))
	if err != nil {
		return "", errors.New("Choose an existing destination folder")
	}
	return filepath.Join(dir, name), nil
}
