package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Only an explicit request to edit a saved Mod opens an editing session.
// Never forward an ambiguous request or select an arbitrary registration.
var savedIntent = regexp.MustCompile(`(?is)^(?:please\s+)?(change|edit|revise)\s+my\s+saved\s+(panel|dashboard|mod|form)((?:\s|:).*)?$`)

type savedEditIntent struct {
	name  string
	panel bool
	form  bool
}

func (w *workspace) savedEditRequest(text string) bool {
	_, ok := w.matchSavedEdit(text)
	return ok
}

func (w *workspace) matchSavedEdit(text string) (savedEditIntent, bool) {
	match := savedIntent.FindStringSubmatch(strings.TrimSuffix(strings.TrimSpace(text), "."))
	if match == nil {
		return savedEditIntent{}, false
	}
	intent := savedEditIntent{name: strings.TrimSpace(match[3])}
	switch strings.ToLower(match[2]) {
	case "form":
		intent.form = true
		return intent, true
	case "panel", "dashboard":
		intent.panel = true
	}
	if intent.name == "" || (!strings.EqualFold(match[1], "change") && !strings.EqualFold(match[2], "panel")) {
		return intent, true
	}
	// Broader phrasing can refer to application source. Check known names
	// without populating the catalog index during follow-up classification.
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		if e.ID == intent.name || e.ID != "" && !e.Disabled && e.Problem == "" && strings.EqualFold(e.Name, intent.name) {
			return intent, true
		}
	}
	return savedEditIntent{}, false
}

func (w *workspace) savedEdit(text string) bool {
	intent, ok := w.matchSavedEdit(text)
	if !ok {
		return false
	}
	if intent.form {
		w.editSavedForm(intent.name)
		return true
	}
	panel, name := intent.panel, intent.name
	if name != "" {
		e := w.modByName(name)
		if e == nil {
			w.notice = "Choose a saved Mod by name or ID · F9 to browse"
			return true
		}
		if panel && e.SchemaVersion != 2 {
			w.notice = "Choose a dashboard in F9"
			return true
		}
		w.reviseNamed(name)
		return true
	}
	var chosen *mod.Entry
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		if !canRevise(*e) || panel && e.SchemaVersion != 2 {
			continue
		}
		if chosen != nil {
			w.notice = "Specify a name with /mod edit or choose in F9"
			return true
		}
		chosen = e
	}
	if chosen == nil {
		w.notice = "No editable Mod found · F9 to browse"
		return true
	}
	if w.reviseMod(*chosen) {
		w.draft.set("")
	}
	return true
}
