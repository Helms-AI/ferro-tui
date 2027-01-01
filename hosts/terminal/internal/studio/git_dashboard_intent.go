package studio

import (
	"regexp"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// A complete request for the built-in dashboard stays local. Additional
// instructions about another project or app belong to ordinary Chat.
var gitDashboardRequest = regexp.MustCompile(`(?i)^(?:please +)?build +(?:me +)?a +git +dashboard(?: +beside +chat)?[.!]?$`)

func (w *workspace) previewGitDashboard() {
	templates, err := mod.DashboardTemplates()
	if err == nil {
		for _, m := range templates {
			if m.Title == "Git dashboard" {
				if w.previewDashboardTemplate(m) {
					w.draft.set("")
				}
				return
			}
		}
	}
	w.notice = "Git dashboard unavailable"
}
