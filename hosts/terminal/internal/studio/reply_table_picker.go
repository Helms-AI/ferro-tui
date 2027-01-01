package studio

const replyTablesMenu = "Reply tables"

// The list displays headings only. A choice always belongs to the reply
// and draft that were visible when the local request opened the picker.
func (w *workspace) chooseReplyTable(design replyTableDesign, sources []string) {
	n := len(w.history)
	question, answer := w.history[n-2], w.history[n-1]
	draft := w.draft.text()
	rows := make([]option, len(sources))
	w.menuAt(replyTablesMenu)
	for i, source := range sources {
		label, detail := replyTableLabel(i, source)
		rows[i] = option{label, detail, func() {
			if w.menu != replyTablesMenu || i >= len(w.mods.formChoices) || &w.mods.formChoices[i] != &rows[i] || !w.canPreviewTemplate() {
				return
			}
			if len(w.history) != n || w.draft.text() != draft || w.active().Pane != "chat" || !completedExchange(&w.history[n-2], &w.history[n-1]) || w.history[n-2].body != question.body || w.history[n-1].who != answer.who || w.history[n-1].body != answer.body {
				w.notice = "Chat changed · Choose a table again"
				return
			}
			w.previewTableSource(design, source)
		}}
	}
	w.mods.formChoices = rows
}
