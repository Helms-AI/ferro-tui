package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Pasted cells stay local, including malformed requests. Only the host's
// existing save review can turn the preview into a registered dashboard.
func (w *workspace) buildSearchableTable(text string) bool {
	if title, matched, err := parseReplyTable(text); matched {
		if err != nil {
			w.notice = err.Error()
			return true
		}
		w.previewReplyTable(title)
		return true
	}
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
	w.previewSearchableTable(t)
	return true
}

func (w *workspace) previewSearchableTable(t mod.TableSnapshot) {
	m, err := mod.SearchableTable(t)
	if err != nil {
		w.notice = err.Error()
		return
	}
	if w.previewDashboardTemplate(m) {
		w.draft.set("")
	}
}

// Never silently substitute an older answer when the last one is incomplete.
func (w *workspace) previewReplyTable(title string) {
	if w.menu != "" || w.active().Pane != "chat" || !w.canPreviewTemplate() {
		return
	}
	n := len(w.history)
	if n < 2 || !completedExchange(&w.history[n-2], &w.history[n-1]) {
		w.notice = "Finish a Chat exchange with a table first"
		return
	}
	sources, err := replyTableSources(w.history[n-1].body)
	if err != nil {
		w.notice = err.Error()
		return
	}
	if len(sources) > 1 {
		w.chooseReplyTable(title, sources)
		return
	}
	if len(sources) == 0 {
		w.notice = "No table in the latest reply"
		return
	}
	w.previewTableSource(title, sources[0])
}
func (w *workspace) previewTableSource(title, body string) {
	t, _, err := parseTableBody(title, body)
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.previewSearchableTable(t)
}
