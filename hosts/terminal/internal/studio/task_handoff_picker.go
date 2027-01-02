package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

const handoffMenu = "Handoff workflow"

type handoffPicker struct {
	pane *node
	back taskReturn
}

func (w *workspace) openTaskHandoff(choose bool) {
	target := w.mods.taskTarget
	if target.marks == 0 && len(w.options()) == 0 {
		w.notice = "No matching tasks · Check the filter"
		return
	}
	pick := &handoffPicker{pane: w.active(), back: taskReturn{target: target, filter: w.query.text(), choice: w.choice}}
	if !choose {
		w.previewHandoffTasks(pick, nil)
		return
	}
	if !w.canPreviewTemplate() {
		return
	}
	refs := w.workflowSnapshot()
	if len(refs) == 0 {
		w.notice = "Save a render-only workflow first"
		return
	}
	w.menuAt(handoffMenu)
	w.mods.handoff = pick
	w.mods.library = refs
	w.mods.libraryChoice = func(ref libraryRef) { w.previewHandoffTasks(pick, &ref) }
}

func (w *workspace) leaveHandoffPicker() {
	pick := w.mods.handoff
	if pick == nil || pick.pane != w.active() {
		w.notice = "Task pane changed · Open tasks again"
	} else if w.restoreTaskList(&pick.back) {
		return
	}
	w.dismissMenuTo("")
}

func (w *workspace) previewHandoffTasks(pick *handoffPicker, ref *libraryRef) {
	target := pick.back.target
	if pick.pane != w.active() || !w.taskOriginCurrent(target) {
		w.notice = "Task pane changed · Open tasks again"
		return
	}
	board := w.taskBoard(target)
	if board == nil {
		return
	}
	query := target.query(pick.back.filter)
	var form mod.Manifest
	var err error
	if ref == nil {
		form, err = board.Manifest.TaskViewHandoff(query)
	} else {
		workflow, problem := w.verifiedWorkflowSource(ref.id)
		if problem != nil || !ref.matches(workflow) {
			w.notice = "Workflow changed · Reopen the picker"
			return
		}
		form, err = board.Manifest.TaskViewHandoffWith(query, *workflow)
	}
	if err != nil {
		w.notice = err.Error()
		return
	}
	if !w.previewFormTemplate(form) {
		w.notice = "Cannot preview the task handoff"
		return
	}
	if target.fromChat {
		w.draft.set("")
	}
}
