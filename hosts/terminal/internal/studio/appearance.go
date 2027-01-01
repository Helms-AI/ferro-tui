package studio

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"
)

// The engine supplies a complete terminal_palette_json projection for the
// requested installed variant. The host never interprets package tokens.
type themeProjection func(appearance) (palette, bool)

type appearance struct {
	Schema   int    `json:"schema_version"`
	Theme    string `json:"theme"`
	Mode     string `json:"mode"`
	Density  string `json:"density"`
	Motion   string `json:"motion"`
	Revision int64  `json:"revision"`
}

func appearancePath() string {
	dir := os.Getenv("FERRO_THEME_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config", "ferro", "ui", "theme")
	}
	return filepath.Join(dir, "appearance.json")
}

func readAppearance(path string) (appearance, bool) {
	// Reopen on each poll so atomic replacements and equal-size writes work.
	const limit = 16 << 10
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return appearance{}, false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return appearance{}, false
	}
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(raw) > limit || !utf8.Valid(raw) || !strictJSONValue(json.NewDecoder(bytes.NewReader(raw)), 1) {
		return appearance{}, false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	a := appearance{Revision: -1}
	if d.Decode(&a) != nil || a.Schema != 1 || a.Theme == "" || a.Revision < 0 ||
		!slices.Contains([]string{"system", "dark", "light", "high-contrast"}, a.Mode) ||
		!slices.Contains([]string{"compact", "comfortable", "touch"}, a.Density) ||
		!slices.Contains([]string{"system", "reduced", "full"}, a.Motion) {
		return appearance{}, false
	}
	_, err = d.Token()
	return a, err == io.EOF
}

var installedThemeID = regexp.MustCompile(`^[a-z0-9-]+\.[a-z0-9-]{1,64}$`)
var themeColor = regexp.MustCompile(`^#[a-fA-F0-9]{6}$`)

func (p palette) validProjection(id string) bool {
	if p.ID != id || strings.TrimSpace(p.Name) == "" || !utf8.ValidString(p.Name) ||
		utf8.RuneCountInString(p.Name) > 80 || clean(p.Name) != p.Name {
		return false
	}
	for _, value := range [...]string{p.Canvas, p.Rail, p.Surface, p.Edge, p.Text, p.Muted,
		p.Quiet, p.Accent, p.Focus, p.Selected, p.Good, p.Warning, p.Danger} {
		if !themeColor.MatchString(value) {
			return false
		}
	}
	return true
}

func (w *workspace) installedPalette(a appearance) (palette, bool) {
	if w.projectTheme != nil && installedThemeID.MatchString(a.Theme) {
		if p, found := w.projectTheme(a); found && p.validProjection(a.Theme) {
			return p, true
		}
	}
	return palette{}, false
}

func (w *workspace) refreshAppearance() {
	a, ok := readAppearance(appearancePath())
	if !ok {
		return
	}
	// The published catalog contains discrete palette IDs. Mode selection for
	// installed variants belongs to the producer, including system appearance.
	p, found := catalogPalette(a.Theme)
	if !found {
		p, found = w.installedPalette(a)
	}
	if found {
		w.sharedPalette = p
	}
	// Keep an unavailable override on disk. An installation can arrive after
	// the preference, even when the shared revision stays unchanged.
	if id := w.prefs.Theme; id != "" && id != a.Theme {
		a.Theme = id
		if local, ok := w.installedPalette(a); ok {
			w.localPalette = local
		}
	} else if id != "" && found && installedThemeID.MatchString(id) {
		w.localPalette = p
	}
}

func (w *workspace) currentPalette() palette {
	if p, found := catalogPalette(w.prefs.Theme); found {
		return p
	}
	if w.prefs.Theme != "" && w.localPalette.ID == w.prefs.Theme {
		return w.localPalette
	}
	if w.sharedPalette.ID != "" {
		return w.sharedPalette
	}
	return spec.Themes[0]
}
