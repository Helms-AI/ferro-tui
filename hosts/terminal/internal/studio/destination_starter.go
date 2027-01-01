package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Replay only complete guide examples. Compound designs use the usual review.
func (w *workspace) startDestinationDashboard(text string) bool {
	request := strings.TrimSpace(text)
	const prefix = "Build a dashboard with a link to "
	if len(request) <= len(prefix) || !strings.EqualFold(request[:len(prefix)], prefix) {
		return false
	}
	value, _, matched, err := requestedDestinationEdit("Add a link to " + request[len(prefix):])
	if !matched || err != nil {
		return false
	}
	label, ok := mod.DestinationLabel(value)
	if !ok {
		return false
	}
	if link, ok := linkedDestination(value); ok {
		label = link.id
	}
	m, err := mod.Dashboard(label+" shortcut", []mod.Component{{Kind: "navigate", Value: string(value)}})
	if err != nil {
		w.notice = err.Error()
	} else if w.previewDashboardTemplate(m) {
		w.draft.set("")
	}
	return true
}
