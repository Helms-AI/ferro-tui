package mod

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func publishTemplate(destination string, raw []byte) error {
	if err := publish(destination, raw, ""); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New("File already exists · choose another name")
		}
		return errors.New("Cannot create template · check folder permissions")
	}
	return nil
}

// TemplateExportPath resolves a template destination for review. Only
// create-only publication decides whether the filename is still available.
func TemplateExportPath(path string) (string, error) {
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
