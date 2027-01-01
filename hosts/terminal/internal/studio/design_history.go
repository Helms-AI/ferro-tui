package studio

import (
	"fmt"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const designHistoryMenu = "Design history"

func (w *workspace) stageDashboardHistory(text string) bool {
	name, matched, err := parseDashboardHistory(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	e, err := w.verifiedDashboardSource(name)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	w.showDashboardHistory(*e, w.draft.text())
	return true
}

func (w *workspace) showDashboardHistory(e mod.Entry, request string) {
	if !w.canPreviewTemplate() {
		return
	}
	versions, err := e.DashboardHistory()
	if err != nil {
		w.notice = err.Error()
		return
	}
	if len(versions) == 0 {
		w.notice = "No earlier designs this session"
		return
	}
	w.menuAt(designHistoryMenu)
	rows := make([]option, len(versions))
	for i, version := range versions {
		label := "Previous"
		if i > 0 {
			label = fmt.Sprintf("%d back", i+1)
		}
		title := version.Title
		if title == "" {
			title = "Untitled dashboard"
		}
		rows[i] = option{label: title, detail: label, choose: func() {
			if w.menu != designHistoryMenu || i >= len(w.mods.formChoices) || &w.mods.formChoices[i] != &rows[i] || !w.canPreviewTemplate() {
				return
			}
			current := w.bindingEntry(e.ID, e.Path, e.SchemaVersion)
			if current == nil || current.Digest != e.Digest {
				w.notice = revisionChanged
				return
			}
			prior, err := current.DashboardAt(version)
			if err != nil {
				w.notice = err.Error()
				return
			}
			if w.openVersion(*current, &prior, label) {
				if request != "" && w.draft.text() == request {
					w.draft.set("")
				}
			}
		}}
	}
	w.mods.formChoices = rows
}
