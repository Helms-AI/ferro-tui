package studio

import (
	"regexp"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// A complete request for the built-in dashboard stays local. Additional
// instructions about another project or app belong to ordinary Chat.
var gitDashboardRequest = regexp.MustCompile(`(?i)^(?:please +)?(?:build|create) +(?:me +)?a +git +dashboard(?: +beside +chat)?[.!]?$`)

func (w *workspace) previewNamedDashboard(title string) bool {
	templates, err := mod.DashboardTemplates()
	if err == nil {
		for _, m := range templates {
			if m.Title == title {
				if w.previewDashboardTemplate(m) {
					w.draft.set("")
					return true
				}
				return false
			}
		}
	}
	w.notice = title + " unavailable"
	return false
}
