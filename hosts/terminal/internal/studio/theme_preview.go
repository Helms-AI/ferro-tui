package studio

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const themeMenu = "Preview theme"

var themeStart = regexp.MustCompile(`(?i)^(?:please +)?preview +theme(?:\s+|$)`)
var themeList = regexp.MustCompile(`(?i)^(?:please +)?show +themes[.?!]?$`)

func themeRequest(text string) (string, bool) {
	text = strings.TrimSpace(text)
	if themeList.MatchString(text) {
		return "", true
	}
	prefix := themeStart.FindString(text)
	if prefix == "" {
		return "", false
	}
	return strings.TrimSuffix(text[len(prefix):], "."), true
}

// The saved ID can differ from the rendered palette when the engine supplies
// a fallback for a missing variant or enforces system contrast.
type themeChoice struct {
	ID, Name string
	rendered palette
}

func (w *workspace) availableThemes() []themeChoice {
	a := w.activeAppearance()
	choices := make([]themeChoice, 0, len(spec.Themes))
	for _, builtin := range spec.Themes {
		p, ok := w.resolvePalette(pinnedAppearance(a, builtin.ID))
		if !ok {
			p = builtin
		}
		choices = append(choices, themeChoice{builtin.ID, builtin.Name, p})
	}
	path := appearancePath()
	if w.themeSources.installed == nil || path == "" {
		return choices
	}
	const suffix = ".ferro-theme.json"
	entries, _ := os.ReadDir(filepath.Join(filepath.Dir(path), "themes"))
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), suffix)
		if !ok || !entry.Type().IsRegular() || !validInstalledThemeID(id) {
			continue
		}
		a.Theme = id
		if p, found := w.installedPalette(a); found {
			name := p.Name
			if p.ID != id {
				// The fallback snapshot names the built-in, so retain the
				// package's display name for selection only.
				var label struct {
					Name string `json:"name"`
				}
				if raw, ok := installedSource(id); ok && json.Unmarshal(raw, &label) == nil && validThemeName(label.Name) {
					name = label.Name
				}
			}
			choices = append(choices, themeChoice{id, name, p})
		}
	}
	return choices
}

func (w *workspace) previewTheme(name, request string) {
	themes := w.availableThemes()
	current := name == ""
	if current {
		name = w.currentPalette().ID
		if w.localThemeID != "" && w.prefs.Theme == w.localThemeID {
			name = w.localThemeID
		} else if validInstalledThemeID(w.selection.Theme) && w.prefs.Theme == "" {
			name = w.selection.Theme
		}
	}
	for i, t := range themes {
		if strings.EqualFold(t.Name, name) || strings.EqualFold(t.ID, name) {
			w.menuAt(themeMenu)
			w.themeChoices, w.themeRequest, w.choice = themes, request, i
			return
		}
	}
	if current && w.sharedPalette.ID != "" {
		w.menuAt(themeMenu)
		w.themeChoices, w.themeRequest, w.choice = themes, request, len(themes)
		return
	}
	w.notice = "Unknown theme · Try “Show themes”"
}

func (w *workspace) displayPalette() palette {
	if w.menu == themeMenu {
		if w.choice == len(w.themeChoices) && w.sharedPalette.ID != "" {
			return w.sharedPalette
		}
		if w.choice >= 0 && w.choice < len(w.themeChoices) {
			return w.themeChoices[w.choice].rendered
		}
	}
	return w.currentPalette()
}

func (w *workspace) applyTheme(id string) {
	if w.menu != themeMenu {
		return
	}
	if validInstalledThemeID(id) {
		if _, ok := w.installedPalette(pinnedAppearance(w.activeAppearance(), id)); !ok {
			w.menuAt("")
			w.notice = "Theme unavailable · Reopen the theme picker"
			return
		}
	}
	next := w.prefs
	next.Theme = id
	if err := next.save(w.config); err != nil {
		w.notice = "Cannot save theme · Check settings folder"
		return
	}
	w.prefs.Theme = id
	w.refreshAppearance()
	if w.themeRequest != "" && w.draft.text() == w.themeRequest {
		w.draft.set("")
	}
	w.menuAt("")
	w.notice = "Theme applied · " + w.currentPalette().Name
}

func (p painter) themeSample(r rect) {
	x := r.x + 2
	for _, item := range []struct{ label, color string }{{"Sample", p.Muted}, {"Ready", p.Good}, {"Warning", p.Warning}, {"Error", p.Danger}} {
		p.text(x, r.y+2, len(item.label), item.label, item.color, p.Canvas, false)
		x += len(item.label) + 2
	}
}
