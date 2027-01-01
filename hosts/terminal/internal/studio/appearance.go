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

type themeSources struct {
	builtin, installed themeProjection
}

type appearance struct {
	Schema   int    `json:"schema_version"`
	Theme    string `json:"theme"`
	Mode     string `json:"mode"`
	Density  string `json:"density"`
	Motion   string `json:"motion"`
	Revision uint64 `json:"revision"`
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
	var doc struct {
		appearance
		RequiredRevision *uint64 `json:"revision"`
	}
	if d.Decode(&doc) != nil || doc.RequiredRevision == nil {
		return appearance{}, false
	}
	a := doc.appearance
	a.Revision = *doc.RequiredRevision
	if a.Schema != 1 || a.Theme == "" ||
		!slices.Contains([]string{"system", "dark", "light", "high-contrast"}, a.Mode) ||
		!slices.Contains([]string{"compact", "comfortable", "touch"}, a.Density) ||
		!slices.Contains([]string{"system", "reduced", "full"}, a.Motion) {
		return appearance{}, false
	}
	_, err = d.Token()
	return a, err == io.EOF
}

var themeSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var themeColor = regexp.MustCompile(`^#[a-fA-F0-9]{6}$`)

func validInstalledThemeID(id string) bool {
	author, slug, ok := strings.Cut(id, ".")
	return ok && len(author) <= 64 && len(slug) <= 64 && themeSlug.MatchString(author) && themeSlug.MatchString(slug)
}

func validThemeName(name string) bool {
	return strings.TrimSpace(name) != "" && utf8.ValidString(name) && utf8.RuneCountInString(name) <= 80 && clean(name) == name
}

func (p palette) validProjection(id string) bool {
	if p.ID != id || !validThemeName(p.Name) {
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
	if w.themeSources.installed != nil && validInstalledThemeID(a.Theme) {
		if p, found := w.themeSources.installed(a); found {
			_, fallback := catalogPalette(p.ID)
			if (p.ID == a.Theme || fallback) && p.validProjection(p.ID) {
				return p, true
			}
		}
	}
	return palette{}, false
}

func defaultAppearance() appearance {
	return appearance{Schema: 1, Theme: "ferro", Mode: "system", Density: "comfortable", Motion: "system"}
}

// Local selections identify an exact built-in palette. Shared preferences
// instead ask the engine for the variant matching their appearance mode.
func pinnedAppearance(a appearance, id string) appearance {
	a.Theme = id
	switch id {
	case "paper", "ferro-light", "cobalt-light":
		a.Mode = "light"
	case "high-contrast":
		a.Mode = "high-contrast"
	case "ferro", "obsidian", "cobalt":
		a.Mode = "dark"
	}
	return a
}

func (w *workspace) resolvePalette(a appearance) (palette, bool) {
	if p, ok := catalogPalette(a.Theme); ok {
		if w.themeSources.builtin != nil {
			return w.themeSources.builtin(a)
		}
		return p, true
	}
	return w.installedPalette(a)
}

func (w *workspace) activeAppearance() appearance {
	if w.selection.Schema == 0 {
		return defaultAppearance()
	}
	return w.selection
}

func (w *workspace) refreshAppearance() {
	if a, ok := readAppearance(appearancePath()); ok {
		w.selection = a
	}
	a := w.activeAppearance()
	if w.selection.Schema != 0 || w.themeSources.builtin != nil {
		if p, found := w.resolvePalette(a); found {
			w.sharedPalette = p
		} else if w.themeSources.builtin != nil && (w.sharedPalette.ID == "" || w.sharedPalette.ID == a.Theme) {
			w.sharedPalette, _ = w.resolvePalette(defaultAppearance())
		}
	}
	if w.menu == themeMenu && w.choice >= 0 && w.choice < len(w.themeChoices) {
		choice := &w.themeChoices[w.choice]
		if current, ok := w.resolvePalette(pinnedAppearance(a, choice.ID)); ok {
			choice.rendered = current
		} else {
			choice.rendered = w.sharedPalette
		}
	}
	if id := w.prefs.Theme; id != "" {
		if local, ok := w.resolvePalette(pinnedAppearance(a, id)); ok {
			w.localThemeID, w.localPalette = id, local
		} else {
			w.localThemeID, w.localPalette = "", palette{}
		}
	}
}

func (w *workspace) currentPalette() palette {
	if w.prefs.Theme != "" && w.localThemeID == w.prefs.Theme {
		return w.localPalette
	}
	if p, found := catalogPalette(w.prefs.Theme); found {
		return p
	}
	if w.sharedPalette.ID != "" {
		return w.sharedPalette
	}
	return spec.Themes[0]
}
