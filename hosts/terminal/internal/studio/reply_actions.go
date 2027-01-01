package studio

// Only inspect the latest pair when the command palette opens. Filtering
// and repainting the palette must never parse the reply again.
type replyActions struct {
	options []option
}

func (w *workspace) eligibleReply() bool {
	n := len(w.history)
	return n >= 2 && w.active().Pane == "chat" && !w.binding(w.active()).active() &&
		w.draft.text() == "" && w.busy == "" && w.confirm == nil && !w.parallel.busy() && !w.chat.waiting && len(w.chat.queue) == 0 && w.chat.editing == nil && w.chat.priority == nil && completedExchange(&w.history[n-2], &w.history[n-1])
}

func (w *workspace) replyCommands() *replyActions {
	if w.active().Pane == "agent" {
		reply, ok := w.selectedAgentReply()
		if !ok {
			return nil
		}
		return w.designCommands(reply.body, func() bool {
			current, ok := w.selectedAgentReply()
			return ok && current == reply
		}, false)
	}
	if !w.eligibleReply() {
		return nil
	}
	n := len(w.history)
	question, author, body := w.history[n-2].body, w.history[n-1].who, w.history[n-1].body
	return w.designCommands(body, func() bool {
		return len(w.history) == n && w.eligibleReply() && w.history[n-2].body == question && w.history[n-1].body == body && w.history[n-1].who == author
	}, true)
}

func (w *workspace) designCommands(body string, current func() bool, allowTable bool) *replyActions {
	a := &replyActions{}
	available := availableReplyDesigns(body)
	add := func(label string, open func()) {
		a.options = append(a.options, option{label, "Preview", func() {
			if w.menu != "Commands" || w.mods.replyActions != a {
				return
			}
			if !current() {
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
	if allowTable && available.table {
		add("Make reply table searchable", func() { w.previewReplyTable("Chat table") })
	}
	if available.checklist {
		add("Create board from checklist", func() { w.previewChecklist("Project board", body, false) })
	}
	if len(a.options) == 0 {
		return nil
	}
	return a
}
