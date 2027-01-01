package studio

import (
	"regexp"
	"strings"
)

var dashboardRestoreStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:restore|preview\s+previous)\s+dashboard(?:\s+|:|$)`)

// Both phrases open a preview. The builder owns review and saving, and a
// failed lookup leaves the request in Chat for a local correction.
func (w *workspace) dashboardRestoreIntent(text string) bool {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := dashboardRestoreStart.FindString(text)
	if prefix == "" {
		return false
	}
	source := strings.TrimSpace(text[len(prefix):])
	if source == "" || strings.HasSuffix(prefix, ":") || clean(text) != text {
		w.notice = "Try “Restore dashboard Pulse”"
		return true
	}
	entry, err := w.verifiedDashboardSource(source)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.previewPreviousDashboard(*entry) {
		w.draft.set("")
	}
	return true
}
