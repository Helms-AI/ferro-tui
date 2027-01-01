package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Pasted cells stay local, including malformed requests. Only the host's
// existing save review can turn the preview into a registered dashboard.
func (w *workspace) buildSearchableTable(text string) bool {
	if board, title, matched, err := parseTableAppend(text); matched {
		if err != nil {
			w.notice = err.Error()
			return true
		}
		if w.menu != "" || w.active().Pane != "chat" || !w.canPreviewTemplate() {
			return true
		}
		if target, ok := w.replyBoard(board); ok {
			w.routeReplyTable(replyTableDesign{title: title, target: target})
		}
		return true
	}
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
	chat := w.active().Pane == "chat"
	if w.previewDashboardTemplate(m) && chat {
		w.draft.set("")
	}
}

// Never silently substitute an older answer when the last one is incomplete.
func (w *workspace) previewReplyTable(title string) {
	w.routeReplyTable(replyTableDesign{title: title})
}

type replyTableDesign struct {
	title  string
	target libraryRef
}

func (w *workspace) routeReplyTable(design replyTableDesign) {
	if w.menu != "" || w.active().Pane != "chat" || !w.canPreviewTemplate() {
		return
	}
	n := len(w.history)
	if n < 2 || !completedExchange(&w.history[n-2], &w.history[n-1]) {
		w.notice = "Finish a Chat exchange with a table first"
		return
	}
	question, answer := w.history[n-2], w.history[n-1]
	draft := w.draft.text()
	w.offerReplyTables(design, answer.body, func() bool {
		return !(len(w.history) != n || w.draft.text() != draft || w.active().Pane != "chat" || !completedExchange(&w.history[n-2], &w.history[n-1]) || w.history[n-2].body != question.body || w.history[n-1].who != answer.who || w.history[n-1].body != answer.body)
	})
}

func (w *workspace) offerReplyTables(design replyTableDesign, body string, current func() bool) {
	sources, err := replyTableSources(body)
	if err != nil {
		w.notice = err.Error()
		return
	}
	if len(sources) > 1 {
		w.chooseReplyTable(design, sources, current)
		return
	}
	if len(sources) == 0 {
		w.notice = "No table in the latest reply"
		return
	}
	w.previewTableSource(design, sources[0])
}

func (w *workspace) previewTableSource(design replyTableDesign, body string) {
	t, _, err := parseTableBody(design.title, body)
	if err != nil {
		w.notice = err.Error()
		return
	}
	if design.target.id != "" {
		if w.previewBoardChange(design.target, w.draft.text(), func(d *mod.Draft) error { return d.AddSearchableTable(t) }) != nil {
			w.draft.set("")
		}
		return
	}
	w.previewSearchableTable(t)
}
