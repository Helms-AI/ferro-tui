package studio

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

//go:embed workspace.json
var compiled []byte

type palette struct{ ID, Name, Canvas, Rail, Surface, Edge, Text, Muted, Quiet, Accent, Focus, Selected, Good, Warning, Danger string }
type manifest struct {
	Schema  int `json:"schema_version"`
	Version string
	Views   []string
	Themes  []palette
	Actions []runner.Command
}

func contract() manifest {
	var m manifest
	if json.Unmarshal(compiled, &m) != nil || m.Schema != 1 || len(m.Views) != 3 || len(m.Themes) < 1 || len(m.Actions) == 0 {
		panic("invalid embedded Ferro contract")
	}
	return m
}

var spec = contract()
var identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,39}$`)
var modes = []string{"Review", "Read only", "Auto edit"}
var efforts = []string{"Default", "Low", "Medium", "High"}

type preferences struct {
	Start, Agent, Theme, Mode, Effort string
	Models                            map[string]string
	Layouts                           map[string]node
}

func defaults() preferences {
	p := preferences{Start: "Chat", Theme: "ferro", Mode: "Review", Effort: "Default", Models: map[string]string{}, Layouts: map[string]node{}}
	for _, name := range spec.Views {
		p.Layouts[name] = preset(name)
	}
	return p
}
func (p preferences) palette() palette {
	for _, v := range spec.Themes {
		if v.ID == p.Theme {
			return v
		}
	}
	return spec.Themes[0]
}
func loadSettings(dir string) (preferences, error) {
	b, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if errors.Is(err, os.ErrNotExist) {
		return defaults(), nil
	}
	if err != nil {
		return defaults(), err
	}
	p := defaults()
	if json.Unmarshal(b, &p) != nil || p.Layouts == nil || p.Models == nil || !slices.Contains(modes, p.Mode) || !slices.Contains(efforts, p.Effort) || p.palette().ID != p.Theme {
		return defaults(), errors.New("invalid settings.json")
	}
	if _, ok := p.Layouts[p.Start]; !ok {
		return defaults(), errors.New("invalid startup layout")
	}
	for name, n := range p.Layouts {
		if !identifier.MatchString(name) || n.validate(0) != nil {
			return defaults(), fmt.Errorf("invalid layout %q", name)
		}
	}
	return p, nil
}
func (p preferences) save(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".preferences-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err = enc.Encode(p); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, "settings.json"))
}
