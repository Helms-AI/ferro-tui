package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const contributionGuide = "Mod contributions"
const menuContributions = "Menu entries"

var showMenuMods = regexp.MustCompile(`(?i)^(?:please +)?show +mods +in +`)

func contributionItems() []modGuideItem {
	c := mod.Contributions()
	items := []modGuideItem{{"Launch shortcuts", "F9 · Alt+1–9", "Show Mod shortcuts"}}
	for _, menu := range c.Menus {
		items = append(items, modGuideItem{"Menu · " + menu, "Browse Mods", "Show Mods in " + menu})
	}
	return items
}

func (w *workspace) browseMenuMods(text string) {
	name := strings.TrimSpace(strings.TrimPrefix(text, showMenuMods.FindString(text)))
	if name == "" || clean(text) != text {
		w.notice = "Try “Show Mods in Tools”"
		return
	}
	var rows []option
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		if e.Disabled || e.Problem != "" || !strings.EqualFold(e.Menu, name) {
			continue
		}
		ref := libraryRef{e.Name, e.ID, e.Path, e.Digest}
		index := len(rows)
		rows = append(rows, option{e.Name, e.Menu + " · " + e.ID, func() {
			if w.menu != menuContributions || index >= len(w.mods.formChoices) || &w.mods.formChoices[index] != &rows[index] {
				return
			}
			current := w.modNamed(ref.id)
			if !ref.matches(current) || !current.Current() || current.Disabled || current.Problem != "" || len(w.mods.catalogIndex().byID[ref.id]) != 1 || w.mods.catalogIndex().duplicatePaths[ref.path] {
				w.notice = "Mod changed · Reopen menu entries"
				return
			}
			w.mods.path = ref.path
			w.menuAt(modDetailMenu)
		}})
	}
	if len(rows) == 0 {
		w.notice = "No active Mods in this menu · F9 to browse"
		return
	}
	w.menuAt(menuContributions)
	w.mods.formChoices = rows
}
