package studio

import (
	"fmt"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Resolve all sources before changing the builder. A partial dashboard would
// hide missing data behind an otherwise usable preview.
func (w *workspace) startMetricRollup(text string) bool {
	names, matched, err := parseMetricRollup(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if !w.canPreviewTemplate() {
		return true
	}
	view := make([]mod.Component, 0, len(names))
	seen := make(map[string]bool, len(names))
	for i, name := range names {
		id, err := w.metricReferenceID(name)
		if err != nil {
			w.notice = fmt.Sprintf("Source %d · %s", i+1, err)
			return true
		}
		if seen[id] {
			w.notice = fmt.Sprintf("Source %d repeats a dashboard", i+1)
			return true
		}
		seen[id] = true
		view = append(view, mod.Component{Kind: "metrics", Value: "dashboard:" + id})
	}
	m, err := mod.Dashboard("Live metrics", view)
	if err != nil {
		w.notice = err.Error()
	} else if w.previewDashboardTemplate(m) {
		w.draft.set("")
	}
	return true
}
