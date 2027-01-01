package studio

// Only inspect the latest pair when the command palette opens. Filtering
// and repainting the palette must never parse the reply again.
type replyActions struct {
	question, author, body string
	options                []option
}

func (w *workspace) eligibleReply() bool {
	n := len(w.history)
	return n >= 2 && w.active().Pane == "chat" && !w.binding(w.active()).active() &&
		w.draft.text() == "" && w.busy == "" && w.confirm == nil && !w.parallel.busy() && !w.chat.waiting && len(w.chat.queue) == 0 && w.chat.editing == nil && w.chat.priority == nil && completedExchange(&w.history[n-2], &w.history[n-1])
}

func (w *workspace) replyCommands() *replyActions {
	if !w.eligibleReply() {
		return nil
	}
	n := len(w.history)
	a := &replyActions{question: w.history[n-2].body, author: w.history[n-1].who, body: w.history[n-1].body}
	available := availableReplyDesigns(a.body)
	add := func(label string, open func()) {
		a.options = append(a.options, option{label, "Preview", func() {
			if w.menu != "Commands" || w.mods.replyActions != a {
				return
			}
			if len(w.history) != n || !w.eligibleReply() || w.history[n-2].body != a.question || w.history[n-1].body != a.body || w.history[n-1].who != a.author {
				w.notice = "Chat changed · Reopen commands"
				return
			}
			if !w.canPreviewTemplate() {
				return
			}
			w.menuAt("")
			open()
		}})
	}
	if available.table {
		add("Make reply table searchable", func() { w.previewReplyTable("Chat table") })
	}
	if available.checklist {
		add("Create board from checklist", func() { w.buildChecklistBoard("Turn this checklist into a project board") })
	}
	if len(a.options) == 0 {
		return nil
	}
	return a
}
