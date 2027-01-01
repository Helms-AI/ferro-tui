package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Replay only complete guide examples. Compound designs use the usual review.
func (w *workspace) startDestinationDashboard(text string) bool {
	request := strings.TrimSuffix(strings.TrimSpace(text), ".")
	const prefix = "Build a dashboard with a link to "
	if len(request) <= len(prefix) || !strings.EqualFold(request[:len(prefix)], prefix) {
		return false
	}
	for _, value := range mod.DashboardCapabilities().Destinations {
		label, ok := mod.DestinationLabel(mod.DestinationID(value))
		if !ok || !strings.EqualFold(request[len(prefix):], label) {
			continue
		}
		m, err := mod.Dashboard(label+" shortcut", []mod.Component{{Kind: "navigate", Value: value}})
		if err != nil {
			w.notice = err.Error()
		} else if w.previewDashboardTemplate(m) {
			w.draft.set("")
		}
		return true
	}
	return false
}
