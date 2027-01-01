package mod

import (
	"errors"
	"path/filepath"
)

// ManifestCheck contains only public structural counts and host diagnostics.
type ManifestCheck struct {
	Valid          bool   `json:"valid"`
	SchemaVersion  int    `json:"schema_version"`
	FieldCount     int    `json:"field_count"`
	CommandCount   int    `json:"command_count"`
	ComponentCount int    `json:"component_count"`
	Issue          string `json:"issue"`
}

// CheckManifest validates one file without registering it or resolving programs.
func CheckManifest(path string) (ManifestCheck, error) {
	const unreadable = "Expected a readable manifest file up to 16 KiB"
	if path == "" || !safe(path, 4096) || path[len(path)-1] == filepath.Separator {
		return invalidManifest(unreadable)
	}
	dir, err := folder(filepath.Dir(path))
	if err != nil {
		return invalidManifest(unreadable)
	}
	raw, err := read(filepath.Join(dir, filepath.Base(path)), sourceLimit)
	if err != nil {
		return invalidManifest(unreadable)
	}
	// Keep decoder and validator diagnostics private. Both can contain
	// user-defined identifiers, placeholders or arbitrary property names.
	var m Manifest
	if err := decode(raw, &m); err != nil {
		return invalidManifest("Invalid manifest JSON · check syntax and property names")
	}
	if err := Validate(m); err != nil {
		var problem *DashboardCompatibilityError
		if errors.As(err, &problem) {
			return invalidManifest(problem.Error())
		}
		return invalidManifest("Invalid Mod manifest · check schema and required fields")
	}
	return ManifestCheck{
		Valid: true, SchemaVersion: m.SchemaVersion,
		FieldCount: len(m.Fields), CommandCount: len(m.Commands), ComponentCount: componentCount(m.View),
	}, nil
}

func invalidManifest(issue string) (ManifestCheck, error) {
	return ManifestCheck{Issue: issue}, errors.New(issue)
}

// Called only for validated views, including all inactive tabs.
func componentCount(view []Component) int {
	count := len(view)
	for _, node := range view {
		count += componentCount(node.Children)
	}
	return count
}
