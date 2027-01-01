package studio

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/hostspec"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

var compiled = hostspec.Workspace()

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
	if json.Unmarshal(compiled, &m) != nil || m.Schema != 1 || !validViews(m.Views) || len(m.Themes) < 1 || len(m.Actions) == 0 {
		panic("invalid embedded Ferro contract")
	}
	return m
}

var spec = contract()
var identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,39}$`)
var layoutNamePattern = regexp.MustCompile(`^[a-zA-Z0-9]( ?[a-zA-Z0-9._-])*$`)
var modes = []string{"Review", "Read only", "Auto edit"}
var efforts = []string{"Default", "Low", "Medium", "High"}

type preferences struct {
	ProviderModels             bool                   `json:"provider_models,omitempty"`
	ChatStyle                  string                 `json:"chat_style,omitempty"`
	CompactSettings            bool                   `json:"compact_settings,omitempty"`
	CompactDiagnostics         bool                   `json:"compact_diagnostics,omitempty"`
	Panes                      map[string]paneBinding `json:"pane_bindings,omitempty"`
	ModDirectory               string                 `json:"mod_directory,omitempty"`
	Start, Agent, Mode, Effort string
	Theme                      string `json:"Theme,omitempty"`
	Models                     map[string]string
	Efforts                    map[string]string `json:"Efforts,omitempty"`
	Layouts                    map[string]node
	priorMode                  string
	resetAuto                  bool
}

func effortChoices(id string) []string {
	switch id {
	case "codex":
		return []string{"Default", "None", "Minimal", "Low", "Medium", "High", "Extra high"}
	case "claude":
		return []string{"Default", "Low", "Medium", "High", "Extra high", "Max"}
	}
	return nil
}

// The original shared setting remains the fallback for providers that have
// not received an explicit choice since upgrading.
func (p preferences) effort(id string) string {
	choices := effortChoices(id)
	if value := p.Efforts[id]; slices.Contains(choices, value) {
		return value
	}
	if slices.Contains(choices, p.Effort) {
		return p.Effort
	}
	return "Default"
}

func (p preferences) requestEffort(id string) string {
	value := p.effort(id)
	switch value {
	case "Default":
		return ""
	case "Extra high":
		return "xhigh"
	}
	return strings.ToLower(value)
}

func (p preferences) withoutApproval() preferences {
	if p.Mode == "Auto edit" {
		p.Mode = "Review"
		if p.priorMode == "Read only" {
			p.Mode = "Read only"
		}
	}
	p.priorMode = ""
	return p
}

// MarshalJSON keeps a session's approval out of every preference write,
// including saves triggered by unrelated layout and theme changes.
func (p preferences) MarshalJSON() ([]byte, error) {
	type storedPreferences preferences
	return json.Marshal(storedPreferences(p.withoutApproval()))
}

func defaults() preferences {
	p := preferences{Start: "Chat", Mode: "Review", Effort: "Default", Models: map[string]string{}, Layouts: map[string]node{}}
	for _, name := range spec.Views {
		p.Layouts[name] = preset(name)
	}
	return p
}
func catalogPalette(id string) (palette, bool) {
	for _, v := range spec.Themes {
		if v.ID == id {
			return v, true
		}
	}
	return palette{}, false
}

func (p preferences) palette() palette {
	if v, ok := catalogPalette(p.Theme); ok {
		return v
	}
	return spec.Themes[0]
}
func validLayoutName(name string) bool {
	return len(name) <= 40 && layoutNamePattern.MatchString(name)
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
	if json.Unmarshal(b, &p) != nil || p.Layouts == nil || p.Models == nil || !slices.Contains(modes, p.Mode) || !slices.Contains(efforts, p.Effort) {
		return defaults(), errors.New("invalid settings.json")
	}
	if _, ok := p.Layouts[p.Start]; !ok {
		return defaults(), errors.New("invalid startup layout")
	}
	for name, n := range p.Layouts {
		if !validLayoutName(name) || n.validate(0) != nil {
			return defaults(), fmt.Errorf("invalid layout %q", name)
		}
	}
	// Never honor an approval saved by an earlier release.
	if p.Mode == "Auto edit" {
		p.Mode, p.resetAuto = "Review", true
	}
	return p, nil
}

func (w *workspace) restoreEditPolicy() {
	w.prefs = w.prefs.withoutApproval()
	if !w.prefs.resetAuto {
		return
	}
	w.prefs.resetAuto = false
	w.notice = "Auto edit reset to Review · F5 to enable for this session"
	w.saveEditPolicy("Auto edit reset to Review")
}

func (w *workspace) chooseEditPolicy() {
	switch {
	case w.busy != "":
		w.notice = "Finish the task first"
	case w.proposal.kind == "diff" && w.prefs.Mode != "Auto edit":
		w.notice = "F6 · Apply or discard the pending edit first"
	default:
		w.menuAt("Edit policy")
		w.choice = max(0, slices.Index(modes, w.prefs.Mode))
	}
}

func (w *workspace) saveEditPolicy(fallback string) {
	if err := w.prefs.save(w.config); err != nil {
		// Report the cause without leaking temporary filenames into the UI.
		if cause := errors.Unwrap(err); cause != nil {
			err = cause
		}
		w.notice = fallback + " · Cannot save settings · " + err.Error()
	}
}

func (w *workspace) setEditPolicy(mode string) {
	finish := func() {
		w.menuAt("Settings")
		for i, row := range w.options() {
			if row.label == "Edit policy" {
				w.choice = i
				break
			}
		}
	}
	if w.prefs.Mode == mode {
		finish()
		return
	}
	if mode == "Auto edit" {
		w.ask("Automatically apply edits to existing .ferro files in this project for this session only? Agent handoffs still require review. Restart restores your saved policy.", func() {
			w.prefs.priorMode, w.prefs.Mode = w.prefs.Mode, mode
			finish()
		})
		w.approval = policyApproval
		return
	}
	w.prefs.Mode, w.prefs.priorMode = mode, ""
	finish()
	w.saveEditPolicy(mode + " for this session")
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
