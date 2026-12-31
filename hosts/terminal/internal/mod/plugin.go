package mod

import (
	"errors"
	"path/filepath"
	"strings"
)

// A v1 single-program plugin can provide fixed arguments without publishing
// a separate Mod manifest. The executable name and checksum are mandatory.
type plugin struct {
	SchemaVersion int      `json:"schema_version"`
	ID            string   `json:"id"`
	Label         string   `json:"label"`
	Detail        string   `json:"detail"`
	Program       string   `json:"program"`
	Args          []string `json:"args"`
	SHA256        string   `json:"sha256"`
}

func companion(path string) string {
	for _, suffix := range []string{cliSuffix, pluginSuffix} {
		if name, ok := strings.CutSuffix(path, suffix); ok {
			return name
		}
	}
	return ""
}

func (e Entry) parse(source string) (Manifest, error) {
	if !strings.HasSuffix(e.Path, pluginSuffix) {
		return parseManifest(source)
	}
	var p plugin
	if err := decode([]byte(source), &p); err != nil {
		return Manifest{}, err
	}
	binary := companion(e.Path)
	if p.ID != filepath.Base(binary) || p.Program != p.ID && p.Program != binary || !safe(p.Detail, 256) {
		return Manifest{}, errors.New("plugin must name its adjacent CLI")
	}
	m := Manifest{SchemaVersion: p.SchemaVersion, ID: p.ID, Name: p.Label, Menu: "Tools", Commands: []Command{
		{ID: "run", Label: p.Label, Action: "exec", Program: p.ID, Args: p.Args, SHA256: p.SHA256},
	}}
	return m, Validate(m)
}
