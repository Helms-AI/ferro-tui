package studio

const replyTablesMenu = "Reply tables"

// The list displays headings only. A choice always belongs to the reply
// and draft that were visible when the local request opened the picker.
func (w *workspace) chooseReplyTable(design replyTableDesign, sources []string, current func() bool) {
	rows := make([]option, len(sources))
	w.menuAt(replyTablesMenu)
	for i, source := range sources {
		label, detail := replyTableLabel(i, source)
		rows[i] = option{label, detail, func() {
			if w.menu != replyTablesMenu || i >= len(w.mods.formChoices) || &w.mods.formChoices[i] != &rows[i] || !w.canPreviewTemplate() {
				return
			}
			if !current() {
				w.notice = "Chat changed · Choose a table again"
				return
			}
			w.previewTableSource(design, source)
		}}
	}
	w.mods.formChoices = rows
}
