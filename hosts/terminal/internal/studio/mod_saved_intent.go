package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"regexp"
	"strings"
)

// Only an explicit request to edit a saved Mod opens an editing session.
// Never forward an ambiguous request or select an arbitrary registration.
var savedIntent = regexp.MustCompile(`(?i)^(?:please )?(?:change|edit|revise) my saved (panel|dashboard|mod)(?: (.+))?$`)

func (w *workspace) savedEdit(text string) bool {
	match := savedIntent.FindStringSubmatch(strings.TrimSuffix(strings.TrimSpace(text), "."))
	if match == nil {
		return false
	}
	panel := !strings.EqualFold(match[1], "mod")
	name := strings.TrimSpace(match[2])
	if name != "" {
		e := w.modByName(name)
		if e == nil {
			return false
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
