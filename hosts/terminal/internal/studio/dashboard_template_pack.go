package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

const templatePackMenu = "File templates"

func (w *workspace) openTemplatePack(templates []mod.Manifest) {
	if !w.canPreviewTemplate() {
		return
	}
	w.menuAt(templatePackMenu)
	w.mods.pack = templates
}

func (w *workspace) packOptions() []option {
	rows := make([]option, 0, len(w.mods.pack))
	for i := range w.mods.pack {
		template := &w.mods.pack[i]
		rows = append(rows, option{template.Title, "", func() {
			if w.menu == templatePackMenu && i < len(w.mods.pack) && &w.mods.pack[i] == template {
				w.previewDashboardTemplate(*template)
			}
		}})
	}
	return rows
}
