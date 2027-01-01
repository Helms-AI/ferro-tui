package studio

import (
	"regexp"
	"slices"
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

func (w *workspace) previewPalettes() []palette {
	if w.localPalette.ID != "" && w.localPalette.ID == w.prefs.Theme {
		return append(slices.Clip(spec.Themes), w.localPalette)
	}
	return spec.Themes
}

func (w *workspace) previewTheme(name, request string) {
	themes := w.previewPalettes()
	if name == "" {
		name = w.currentPalette().ID
		if !slices.ContainsFunc(themes, func(p palette) bool { return p.ID == name }) {
			w.menuAt(themeMenu)
			w.themeRequest, w.choice = request, len(themes)
			return
		}
	}
	for i, t := range themes {
		if strings.EqualFold(t.Name, name) || strings.EqualFold(t.ID, name) {
			w.menuAt(themeMenu)
			w.themeRequest = request
			w.choice = i
			return
		}
	}
	w.notice = "Unknown theme · Try “Show themes”"
}

func (w *workspace) displayPalette() palette {
	if w.menu != themeMenu {
		return w.currentPalette()
	}
	themes := w.previewPalettes()
	if w.choice == len(themes) && w.sharedPalette.ID != "" {
		return w.sharedPalette
	}
	if w.choice >= 0 && w.choice < len(themes) {
		return themes[w.choice]
	}
	return w.currentPalette()
}

func (w *workspace) applyTheme(id string) {
	if w.menu != themeMenu {
		return
	}
	next := w.prefs
	next.Theme = id
	if err := next.save(w.config); err != nil {
		w.notice = "Cannot save theme · Check settings folder"
		return
	}
	w.prefs.Theme = id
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
