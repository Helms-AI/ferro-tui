package studio

import (
	"regexp"
	"strings"
)

var dashboardInspectStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:explain|inspect)\s+dashboard(?:\s+|:|$)`)

// Keep failed inspections local so an unavailable dashboard name is never
// forwarded to a provider. Only opening its outline consumes the draft.
func (w *workspace) dashboardInspectIntent(text string) bool {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := dashboardInspectStart.FindString(text)
	if prefix == "" {
		return false
	}
	source := strings.TrimSpace(text[len(prefix):])
	if source == "" || strings.HasSuffix(prefix, ":") || clean(text) != text {
		w.notice = "Try “Explain dashboard Pulse”"
		return true
	}
	entry, err := w.verifiedDashboardSource(source)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	w.inspectDashboard(*entry)
	if w.menu == dashboardInspector {
		w.draft.set("")
	}
	return true
}
