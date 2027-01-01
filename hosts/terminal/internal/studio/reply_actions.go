package studio

// Only snapshot the active source when the command palette opens. Filtering
// and repainting the palette must never parse replies or read files again.
type contextActions struct {
	options []option
}

func (w *workspace) eligibleReply() bool {
	n := len(w.history)
	return n >= 2 && w.active().Pane == "chat" && !w.binding(w.active()).active() &&
		w.draft.text() == "" && w.busy == "" && w.confirm == nil && !w.parallel.busy() && !w.chat.waiting && len(w.chat.queue) == 0 && w.chat.editing == nil && w.chat.priority == nil && completedExchange(&w.history[n-2], &w.history[n-1])
}

func (w *workspace) contextCommands() *contextActions {
	if w.editableDashboard(w.active()) != nil {
		return w.linkedWorkflowActions()
	}
	if w.active().Pane == "mod" {
		return w.workflowActions()
	}
	if w.active().Pane == "agent" {
		reply, ok := w.selectedAgentReply()
		if !ok {
			return nil
		}
		actions := w.designCommands(reply.body, func() bool {
			current, ok := w.selectedAgentReply()
			return ok && current == reply
		}, "Agent table")
		if actions != nil {
			w.offerCombinedBoard(actions, reply)
		}
		return actions
	}
	if !w.eligibleReply() {
		return nil
	}
	n := len(w.history)
	question, author, body := w.history[n-2].body, w.history[n-1].who, w.history[n-1].body
	return w.designCommands(body, func() bool {
		return len(w.history) == n && w.eligibleReply() && w.history[n-2].body == question && w.history[n-1].body == body && w.history[n-1].who == author
	}, "Chat table")
}

func (w *workspace) designCommands(body string, current func() bool, title string) *contextActions {
	a := &contextActions{}
	available := availableReplyDesigns(body)
	add := func(label string, open func()) {
		a.options = append(a.options, option{label, "Preview", func() {
			if w.menu != "Commands" || w.mods.contextActions != a {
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
	if available.table {
		add("Make reply table searchable", func() { w.offerReplyTables(replyTableDesign{title: title}, body, current) })
	}
	if available.checklist {
		if len(w.dashboardChoices(1)) > 0 {
			add("Add checklist to board", func() { w.chooseChecklistBoard(body, current) })
		}
		add("Create board from checklist", func() { w.previewChecklist("Project board", body, false) })
	}
	if len(a.options) == 0 {
		return nil
	}
	return a
}
