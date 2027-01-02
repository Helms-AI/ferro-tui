package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const dashboardTemplatesMenu = "Dashboard templates"
const dashboardTemplatesCommand = "/mod templates"

func (w *workspace) templateRequest(text string) bool {
	switch strings.TrimRight(strings.ToLower(text), "?.!") {
	case "show me dashboard templates", "show dashboard templates", "build a dashboard from a template", "create a dashboard from a template":
	default:
		if text != dashboardTemplatesCommand || w.modByName("templates") != nil {
			return false
		}
	}
	return true
}
func (w *workspace) browseTemplates(text string) bool {
	if !w.templateRequest(text) {
		return false
	}
	if !w.canPreviewTemplate() {
		return true
	}
	templates, err := mod.DashboardTemplates()
	if err != nil || len(templates) == 0 {
		w.notice = "Dashboard templates unavailable"
		return true
	}
	w.menuAt(dashboardTemplatesMenu)
	w.mods.templates = templates
	return true
}

func (w *workspace) templateOptions() []option {
	rows := make([]option, 0, len(w.mods.templates))
	for _, template := range w.mods.templates {
		rows = append(rows, option{template.Title, "", func() {
			if w.previewDashboardTemplate(template) {
				w.draft.set("")
			}
		}})
	}
	return rows
}
