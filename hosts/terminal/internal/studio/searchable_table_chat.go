package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Pasted cells stay local, including malformed requests. Only the host's
// existing save review can turn the preview into a registered dashboard.
func (w *workspace) buildSearchableTable(text string) bool {
	t, matched, err := parseTablePaste(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.menu != "" || w.active().Pane != "chat" || !w.canPreviewTemplate() {
		return true
	}
	m, err := mod.SearchableTable(t)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.previewDashboardTemplate(m) {
		w.draft.set("")
	}
	return true
}
