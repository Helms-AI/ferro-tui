package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type shortcutSearch struct {
	query  string
	choice int
}

func (w *workspace) backToShortcuts() {
	prior := w.mods.shortcutBack
	w.menuAt("")
	w.browseShortcuts()
	if w.menu == shortcutGuide {
		w.query.set(prior.query)
		w.choice = min(prior.choice, max(0, len(w.options())-1))
	}
}

const shortcutGuide = "Mod shortcuts"
const shortcutSlots = "Choose F9 shortcut"

func shortcutQuestion(text string) bool {
	switch strings.TrimRight(strings.ToLower(strings.TrimSpace(text)), "?.!") {
	case "show mod shortcuts", "show my mod shortcuts", "what mod shortcuts are available":
		return true
	}
	return false
}

// Freeze catalog identities once per search. Only read a file after selection.
func (w *workspace) browseShortcuts() {
	request := w.draft.text()
	var rows []option
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		if w.bindingEntry(e.ID, e.Path, e.SchemaVersion) != e {
			continue
		}
		ref := paneModRef{e.ID, e.SchemaVersion, libraryRef{e.Name, e.ID, e.Path, e.Digest}}
		detail := "Unassigned"
		if e.OpenKey.Valid() {
			detail = "Alt+" + string(e.OpenKey)
		}
		index := len(rows)
		rows = append(rows, option{e.Name, detail + " · " + e.ID, func() {
			if w.menu != shortcutGuide || len(w.mods.formChoices) <= index || &rows[index] != &w.mods.formChoices[index] {
				return
			}
			if w.draft.text() != request {
				w.notice = "Draft changed · Reopen Mod shortcuts"
				return
			}
			w.chooseShortcut(ref)
		}})
	}
	if len(rows) == 0 {
		w.notice = "No available dashboards or workflows · F9 to browse"
		return
	}
	w.menuAt(shortcutGuide)
	w.mods.formChoices = rows
}

func (w *workspace) chooseShortcut(ref paneModRef) {
	e, issue := ref.resolve(w)
	if issue != "" {
		w.notice = issue
		return
	}
	kind := "workflow"
	if e.SchemaVersion == mod.DashboardCapabilities().SchemaVersion {
		kind = "dashboard"
	}
	suffix := " for " + kind + " " + e.ID
	var items []modGuideItem
	if e.OpenKey.Valid() {
		items = append(items, modGuideItem{"Clear Alt+" + string(e.OpenKey), e.Name, "Clear shortcut" + suffix})
	}
	for digit := '1'; digit <= '9'; digit++ {
		k := mod.OpenKey(string(digit))
		if k == e.OpenKey || w.keyTaken(k, e.ID) {
			continue
		}
		label := "Alt+" + string(k)
		items = append(items, modGuideItem{label, e.Name, "Set shortcut " + label + suffix})
	}
	if len(items) == 0 {
		w.notice = "All keys assigned · Clear a shortcut first"
		return
	}
	prior := shortcutSearch{w.query.text(), w.choice}
	w.menuAt(shortcutSlots)
	w.mods.shortcutBack = prior
	w.stageGuideOptions(items)
	for i := range w.mods.formChoices {
		row := &w.mods.formChoices[i]
		stage := row.choose
		row.choose = func() {
			if _, problem := ref.resolve(w); problem != "" {
				w.notice = problem
				return
			}
			stage()
		}
	}
}
