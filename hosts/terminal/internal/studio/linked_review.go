package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Bind a review to the painted dashboard, selection and destination. The
// dashboard contributes no text to the request, even when bound over Chat.
type workflowLinkSelection struct {
	pane            *node
	board, workflow libraryRef
	target          string
}

func (w *workspace) selectedWorkflowLink() (workflowLinkSelection, bool) {
	n := w.active()
	board := w.editableDashboard(n)
	if board == nil || n.state.dashboard.reselect || w.prefs.Panes["agent"].active() || len(w.agents) == 0 {
		return workflowLinkSelection{}, false
	}
	view := &n.state.dashboard.view
	i := view.selection()
	if i < 0 || !view.visible(view.cells[i]) {
		return workflowLinkSelection{}, false
	}
	id, ok := mod.WorkflowTarget(mod.DestinationID(view.cells[i].action))
	ref, painted := view.links[linkedMod{id: id}]
	if !ok || !painted || w.mods.catalogIndex().duplicatePaths[board.Path] || !board.Current() {
		return workflowLinkSelection{}, false
	}
	return workflowLinkSelection{pane: n, board: libraryRef{id: board.ID, path: board.Path, digest: board.Digest}, workflow: ref, target: view.selected}, true
}

func (w *workspace) currentWorkflowLink(want workflowLinkSelection) bool {
	current, ok := w.selectedWorkflowLink()
	return ok && current == want
}

func (w *workspace) linkedWorkflowActions() *contextActions {
	link, ok := w.selectedWorkflowLink()
	if !ok || w.busy != "" || w.chat.waiting || len(w.chat.queue) > 0 {
		return nil
	}
	brief, err := w.workflowQuestionSource(link.workflow.id)
	if err != nil || brief.reviewQuestion == "" || brief.path != link.workflow.path || brief.digest != link.workflow.digest {
		return nil
	}
	actions := &contextActions{}
	actions.options = []option{{"Review linked workflow", brief.label, func() {
		if w.menu != "Commands" || w.mods.contextActions != actions {
			return
		}
		if w.confirm != nil || w.busy != "" || w.chat.waiting || len(w.chat.queue) > 0 || !w.currentWorkflowLink(link) {
			w.notice = "Dashboard changed · Reopen commands"
			return
		}
		selected, ok := w.workflowRecipients(brief)
		if !ok {
			return
		}
		w.openWorkflowReview(selected, &brief)
		if w.parallel.form.source == &brief {
			w.parallel.form.linkedReview = &link
		}
	}}}
	return actions
}
