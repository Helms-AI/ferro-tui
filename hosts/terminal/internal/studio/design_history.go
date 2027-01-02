package studio

import (
	"fmt"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const designHistoryMenu = "Design history"

func (w *workspace) stageDesignHistory(text string) bool {
	name, matched, err := parseDashboardHistory(text)
	lookup := w.verifiedDashboardSource
	if !matched {
		name, matched, err = parseWorkflowHistory(text)
		lookup = w.verifiedWorkflowSource
	}
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	e, err := lookup(name)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	w.showDesignHistory(*e, w.draft.text())
	return true
}

func (w *workspace) showDesignHistory(e mod.Entry, request string) {
	if !w.canPreviewTemplate() {
		return
	}
	versions, err := e.DesignHistory()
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
			title = "Untitled design"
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
			prior, err := current.DesignAt(version)
			if err != nil {
				w.notice = err.Error()
				return
			}
			if prior.SchemaVersion == 1 {
				retainFormSettings(&prior, current.Manifest)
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
