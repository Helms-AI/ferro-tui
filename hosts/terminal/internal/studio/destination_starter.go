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
	instruction := "Add a link to " + request[len(prefix):]
	edit, err := w.resolveLocalLink(instruction)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	value, _, matched, err := requestedDestinationEdit(edit)
	if err == errThemeLink {
		w.notice = err.Error()
		return true
	}
	if !matched || err != nil {
		if edit != instruction {
			w.notice = "Build the shortcut first, then choose a tab while editing"
			if statusLinkStart.MatchString(instruction) {
				w.notice = "Try “Build a dashboard with a link to my Status form”"
			}
			return true
		}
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
