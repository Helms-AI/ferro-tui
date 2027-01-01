package mod

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ExportDashboardTemplate creates a portable one-item pack. Use the current
// catalog record, never mutable preview fields or the original registration.
func (e Entry) ExportDashboardTemplate(path string) error {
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
	raw, err := json.Marshal(pack)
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
