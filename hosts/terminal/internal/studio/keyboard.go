package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"slices"
	"strings"
)

const pasteTruncated = "Paste truncated · 16,384 limit"

func (e *editor) edit(k *tcell.EventKey) {
	e.goal = 0
	switch k.Key() {
	case tcell.KeyRune:
		e.insert(k.Rune())
	case tcell.KeyCtrlU:
		e.set("")
	case tcell.KeyHome, tcell.KeyCtrlA:
		e.pos = 0
	case tcell.KeyEnd, tcell.KeyCtrlE:
		e.pos = len(e.runes)
	case tcell.KeyLeft:
		e.pos = e.neighbor(-1)
	case tcell.KeyRight:
		e.pos = e.neighbor(1)
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if e.pos > 0 {
			from := e.neighbor(-1)
			e.runes = slices.Delete(e.runes, from, e.pos)
			e.pos = from
		}
	case tcell.KeyDelete:
		if e.pos < len(e.runes) {
			e.runes = slices.Delete(e.runes, e.pos, e.neighbor(1))
		}
	}
	e.alignCaret()
}
func (w *workspace) key(k *tcell.EventKey) {
	if w.menu == builderMenu && w.confirm == nil {
		w.builderKey(k)
		return
	}
	if (w.menu == workflowDetailMenu || w.menu == stepDetailMenu) && w.confirm == nil && !w.pasting {
		switch k.Key() {
		case tcell.KeyEscape, tcell.KeyCtrlC:
			parent := workflowStepMenu
			if w.menu == workflowDetailMenu {
				parent = workflowLibrary
			}
			w.menu, w.scroll, w.notice = parent, 0, ""
			w.mods.workflowDetail = nil
			return
		case tcell.KeyEnter, tcell.KeyCtrlR:
			d := w.mods.workflowDetail
			if w.menu == workflowDetailMenu {
				if d != nil && k.Key() == tcell.KeyEnter {
					w.openSavedWorkflow(d.ref)
				}
				return
			}
			if d != nil && w.mods.libraryChoice != nil && ((k.Key() == tcell.KeyEnter && d.problem == "") || (k.Key() == tcell.KeyCtrlR && d.reuse)) {
				w.mods.libraryChoice(d.ref)
				if w.menu == stepDetailMenu && w.notice != "" {
					d.reuse = false
					d.problem = "Reopen the picker to refresh"
					w.scroll = 0
				}
			}
			return
		}
	}
	if (w.menu == workflowStepMenu || w.menu == workflowLibrary) && w.confirm == nil && !w.pasting && k.Key() == tcell.KeyTab {
		w.inspectWorkflowDetails()
		return
	}
	if w.menu == workflowStepMenu && w.confirm == nil && !w.pasting && (k.Key() == tcell.KeyEscape || k.Key() == tcell.KeyCtrlC) {
		w.menuAt(builderMenu)
		w.notice = ""
		return
	}
	if w.menu == packInsertMenu && w.confirm == nil && !w.pasting {
		w.packInsertKey(k)
		return
	}
	if w.dockKey(k) {
		return
	}
	bound := w.menu == "" && w.confirm == nil && w.binding(w.active()).active()
	if bound && !w.pasting {
		if w.boundKey(k) {
			return
		}
		switch k.Key() {
		case tcell.KeyCtrlQ, tcell.KeyCtrlC, tcell.KeyCtrlP, tcell.KeyTab, tcell.KeyBacktab:
		case tcell.KeyEscape:
			w.zoom = false
			return
		default:
			if k.Key() < tcell.KeyF1 || k.Key() > tcell.KeyF12 {
				return
			}
		}
	} else if !bound && w.menu == "" && w.confirm == nil && w.transcriptKey(k) {
		return
	}
	key := k.Key()
	if !bound && !recallMotion(k) {
		w.chat.recall = promptRecall{}
	}
	if w.pointer.drag != nil {
		w.pointer.cancel()
		if key == tcell.KeyEscape {
			return
		}
	}
	w.pointer.last = splitClick{}
	if w.pasting {
		if w.confirm != nil {
			return
		}
		var e *editor
		if bound {
			e = w.statusTextField()
			if e == nil {
				return
			}
		} else if w.reviewingMod() {
			e = w.chat.action.textField()
			if e == nil {
				return
			}
		} else if w.menu == modEditor && w.mods.edit != nil {
			e = &w.mods.edit.buffer
		} else if w.menu == "" && w.active().Pane == "mod" {
			e = w.modTextField()
			if e == nil {
				return
			}
		} else if w.menu == wizardMenu && w.wizardText() || w.input != nil || w.filterMenu() || w.menu == "Ask agents" && w.choice == 0 {
			e = &w.query
		} else if w.menu == "" && w.active().Pane == "chat" {
			e = &w.draft
		} else if w.menu == "" && w.active().Pane == "agent" {
			e = &w.parallel.session(w.active().Agent).draft
		} else {
			return
		}
		var r rune
		switch key {
		case tcell.KeyRune:
			r = k.Rune()
		case tcell.KeyEnter, tcell.KeyCtrlJ:
			r = '\n'
		case tcell.KeyTab:
			r = ' '
			if e == w.activeComposer() {
				r = '\t'
			}
		default:
			return
		}
		if r == '\n' && (bound || w.reviewingMod() || w.menu == wizardMenu || w.menu == "" && w.active().Pane == "mod") {
			r = ' '
		}
		if w.pasteTarget != e && e == w.activeComposer() && len(e.runes) < inputLimit {
			e.checkpoint()
			w.pasteTarget = e
		}
		if !e.insert(r) {
			w.notice = pasteTruncated
		} else if d := w.mods.edit; d != nil && e == &d.buffer {
			d.issue = nil
		}
		return
	}
	w.pasteTarget = nil
	w.notice = ""
	if w.confirm != nil {
		switch key {
		case tcell.KeyPgDn:
			w.approvalScroll += 6
		case tcell.KeyPgUp:
			w.approvalScroll = max(0, w.approvalScroll-6)
		}
		if key == tcell.KeyRune && k.Rune() == 'y' && k.Modifiers() == tcell.ModNone {
			do := w.confirm
			w.confirm = nil
			do()
		} else if key == tcell.KeyEscape || key == tcell.KeyCtrlC || k.Rune() == 'n' {
			w.confirm = nil
			w.notice = "Canceled"
		}
		if w.confirm == nil && w.chat.deferred != nil {
			candidate := w.chat.deferred
			w.chat.deferred = nil
			w.offerProposal(candidate, false)
		}
		return
	}
	if w.menu == "Ask agents" && w.parallel.form.draftReview != nil {
		if key == tcell.KeyEscape || key == tcell.KeyCtrlC {
			w.parallel.form = comparisonForm{}
			w.menuAt(builderMenu)
		} else {
			w.questionKey(k)
		}
		return
	}
	if e := w.activeComposer(); e != nil && e.draftKey(k) {
		return
	}
	if w.menu == modEditor {
		w.modEditorKey(k)
		return
	}
	if w.menu == wizardMenu {
		if key == tcell.KeyCtrlC && !w.mods.wizard.fromBuilder {
			w.mods.wizard.design.stop()
			w.menuAt("")
			return
		}
		w.wizardKey(k)
		return
	}
	if w.menu == diagnosisMenu {
		w.diagnosisKey(k)
		return
	}
	if w.menu == modSetup || w.menu == modProblem || w.menu == dashboardInspector {
		w.modActivityKey(k)
		return
	}
	if !bound && w.menu == "" && w.active().Pane == "agent" && w.active().local().finder == nil && w.completeKey(k) {
		return
	}
	if w.menu == "" && w.active().Pane == "agent" && (key == tcell.KeyEscape || key == tcell.KeyCtrlC) {
		if s := w.parallel.session(w.active().Agent); s.cancel != nil {
			s.stop()
			return
		}
		if key == tcell.KeyEscape {
			if w.parallel.session(w.active().Agent).detach() {
				w.notice = "Context removed"
			} else if w.zoom {
				w.zoom = false
			} else {
				w.active().local().scroll = 0
			}
			return
		}
	}
	if key == tcell.KeyCtrlC || key == tcell.KeyCtrlQ {
		if w.chat.priority != nil {
			w.cancelFollowupAction()
			return
		}
		if w.parallel.busy() && w.cancel == nil {
			w.parallel.stop()
			w.notice = "Stopping agent requests"
			return
		}
		if w.cancel != nil {
			w.cancel()
			w.notice = "Stopping…"
		} else {
			w.guardChat("Quit", func() { w.quit = true })
		}
		return
	}
	if w.menu == "Welcome" {
		if key == tcell.KeyEscape {
			w.pick("offline")
		} else {
			w.menuKey(k)
		}
		return
	}
	if w.menu == tableRecordMenu {
		w.tableRecordKey(key)
		return
	}
	if w.menu == workflowMenu && w.workflowReaderKey(k) {
		return
	}
	if key == tcell.KeyEscape && w.menu == "" && w.active().Pane == "chat" && w.cancelFollowupAction() {
		return
	}
	if !bound && w.menu == "" && w.active().Pane == "chat" && w.active().local().finder == nil && w.completeKey(k) {
		return
	}
	if w.markOrderKey(key) {
		return
	}
	if key == tcell.KeyEscape {
		switch {
		case w.menu == dependenciesMenu && w.mods.dependencies != nil && w.mods.dependencies.parent != nil:
			w.restoreDependencies(w.mods.dependencies.parent)
		case (w.menu == dashboardUsageMenu || w.menu == replacementMenu || w.menu == starterMenu || w.menu == dashboardStarterMenu) && w.mods.dependencies != nil:
			w.restoreDependencies(w.mods.dependencies)
		case w.menu == handoffMenu:
			w.leaveHandoffPicker()
		case w.menu == boardChoiceMenu && w.mods.plans != nil:
			w.returnToPlans(w.mods.plans)
		case w.menu == shortcutSlots:
			w.backToShortcuts()
		case w.mods.bindingParent != "" && len(w.mods.bindingRows) > 0:
			w.returnToPaneBindings(w.mods.bindingParent)
		case w.menu == tableValueMenu && w.mods.tables != nil:
			w.filterColumns(w.mods.tables)
		case w.menu == tableColumnMenu && w.mods.tables != nil:
			w.restoreTableSearch(w.mods.tables, false, nil)
		case w.menu == taskListMenu && w.mods.taskTarget.priorSearch != nil:
			w.toggleMarkedReview()
		case w.menu == taskListMenu && w.mods.taskTarget.boardQuery != nil:
			w.returnToProjectBoards(w.mods.taskTarget)
		case w.menu == "Ask agents" && w.parallel.form.taskBack != nil:
			back := w.parallel.form.taskBack
			w.parallel.form = comparisonForm{}
			if !w.restoreTaskList(back) {
				w.dismissMenuTo("")
			}
		case w.menu == templateDetailMenu && w.mods.templateDetail != nil:
			w.restoreTemplateList()
		case w.menu == layoutMapMenu && w.layoutMap.fromPicker:
			w.restoreLayoutPicker()
		case w.menu != "":
			w.dismissMenuTo("")
		case w.cancel != nil:
			w.cancel()
		case w.attachment != "" || w.active().Pane == "chat" && w.chat.handoff.body != "":
			w.chat.attached = nil
			w.chat.staged = false
			w.chat.local = localContext{}
			w.chat.handoff = contextItem{}
			w.attachment = ""
			w.attachmentName = ""
			w.notice = "Context removed"
		case w.zoom:
			w.zoom = false
		default:
			w.active().local().scroll = 0
		}
		return
	}
	switch key {
	case tcell.KeyF1:
		w.menuAt("Shortcuts")
		return
	case tcell.KeyF2, tcell.KeyF3, tcell.KeyF4:
		for _, v := range viewCatalog {
			if v.key == key && slices.Contains(spec.Views, v.name) {
				w.openLayoutShortcut(v.name)
				return
			}
		}
		w.notice = "View unavailable"
		return
	case tcell.KeyF5:
		w.menuAt("Settings")
		return
	case tcell.KeyF6:
		w.menuAt("Review")
		return
	case tcell.KeyF7:
		w.menuAt("Runs")
		return
	case tcell.KeyF8:
		w.chooseAgents()
		return
	case tcell.KeyF9:
		w.menuAt("Mods")
		return
	case tcell.KeyF10, tcell.KeyF11, tcell.KeyF12:
		i := int(key - tcell.KeyF10)
		if names := w.modGroups(); i < len(names) {
			w.openGroup(names[i])
		}
		return
	case tcell.KeyCtrlP:
		w.menuAt("Commands")
		return
	case tcell.KeyCtrlK:
		if w.menu == taskListMenu {
			w.askAboutTaskView("")
			return
		}
		if !w.canAskAgents() {
			w.notice = "Restore the original pane and Comparison in F5"
			return
		}
		if w.menu != "Ask agents" {
			w.askAgents()
		}
		return
	}
	if w.menu != "" {
		w.menuKey(k)
		return
	}
	if key == tcell.KeyEnd && k.Modifiers() == tcell.ModCtrl && (w.active().Pane == "chat" || w.active().Pane == "agent") {
		w.jumpToLatest()
		return
	}
	if key == tcell.KeyCtrlG && w.prefs.Panes["chat"].active() {
		w.notice = "Restore Chat in F5 before attaching"
		return
	}
	if w.boundKey(k) || w.diagnosticKey(k) {
		return
	}
	if k.Modifiers()&tcell.ModAlt != 0 && key == tcell.KeyRune {
		switch k.Rune() {
		case '+', '=':
			w.resize(5)
			return
		case '-':
			w.resize(-5)
			return
		}
	}
	switch key {
	case tcell.KeyTab, tcell.KeyBacktab:
		n := len(w.layout.leaves())
		d := 1
		if key == tcell.KeyBacktab {
			d = -1
		}
		w.focus = (w.focus + n + d) % n
	case tcell.KeyCtrlB:
		w.split("row")
	case tcell.KeyCtrlJ:
		w.split("column")
	case tcell.KeyCtrlW:
		w.closePane()
	case tcell.KeyCtrlO:
		w.menuAt("Choose pane")
	case tcell.KeyCtrlR:
		if w.active().Pane == "chat" {
			w.menuAt(promptMenu)
		} else {
			w.move()
		}
	case tcell.KeyCtrlF:
		w.zoom = !w.zoom
	case tcell.KeyCtrlG:
		w.attach(w.active().Pane)
	case tcell.KeyCtrlY:
		if w.active().Pane == "agent" {
			w.retrySide()
		} else if w.prefs.Panes["chat"].active() {
			w.notice = "Restore Chat in F5"
		} else if w.active().Pane == "chat" && len(w.chat.queue) > 0 && !w.chatRetryAvailable() {
			w.editFollowup(0)
		} else {
			w.retryChat()
		}
	case tcell.KeyCtrlX:
		w.backToWorkspace()
	case tcell.KeyCtrlT:
		w.recheck()
	case tcell.KeyCtrlL:
		w.refresh()
	case tcell.KeyPgUp, tcell.KeyPgDn:
		w.page(key)
	default:
		w.paneKey(k)
	}
}
func (w *workspace) page(key tcell.Key) {
	d := 8
	if key == tcell.KeyPgUp {
		d = -d
	}
	if w.menu == "" && w.dashboardEntry(w.active()) != nil {
		w.modKey(tcell.NewEventKey(key, 0, 0))
		return
	}
	if w.menu == "" && (w.active().Pane == "chat" || w.active().Pane == "agent") {
		d = -d
	}
	if w.menu == "" {
		s := w.active().local()
		s.scroll = max(0, s.scroll+d)
	} else {
		w.scroll = max(0, w.scroll+d)
	}
}
func (w *workspace) menuKey(k *tcell.EventKey) {
	if w.menu == "Mods" && k.Key() == tcell.KeyRune && k.Modifiers() == tcell.ModAlt && !w.pasting {
		key := mod.OpenKey(string(k.Rune()))
		if key.Valid() {
			w.openModKey(key)
			return
		}
	}
	if w.menu == "Pane bindings" && k.Key() == tcell.KeyTab {
		w.revealBinding()
		return
	}
	if w.menu == layoutMapMenu {
		w.mapKey(k.Key())
		return
	}
	if w.menu == tableSearchMenu && k.Key() == tcell.KeyTab {
		w.tableFilterKey()
		return
	}
	if w.menu == dependenciesMenu && k.Key() == tcell.KeyCtrlN {
		w.createDependency()
		return
	}
	if w.menu == dependenciesMenu && k.Key() == tcell.KeyCtrlR {
		w.repairDependency()
		return
	}
	if w.menu == dependenciesMenu && k.Key() == tcell.KeyTab {
		w.followDependency()
		return
	}
	if w.menu == taskListMenu && k.Key() == tcell.KeyCtrlL {
		w.askAboutTaskView(missionBrief + taskMissionObjective)
		return
	}
	if w.menu == taskListMenu && k.Key() == tcell.KeyCtrlG {
		w.toggleMarkedReview()
		return
	}
	if w.menu == taskListMenu && k.Key() == tcell.KeyCtrlT {
		w.markTask()
		return
	}
	if w.menu == taskListMenu && (k.Key() == tcell.KeyCtrlR || k.Key() == tcell.KeyCtrlO) {
		w.openTaskHandoff(k.Key() == tcell.KeyCtrlO)
		return
	}
	if w.menu == taskListMenu && k.Key() == tcell.KeyTab {
		w.enterTask(w.mods.taskTarget, "")
		return
	}
	if (w.menu == templatePackMenu || w.menu == dashboardTemplatesMenu) && k.Key() == tcell.KeyTab {
		w.inspectTemplate()
		return
	}
	if w.menu == savedLayoutsMenu && k.Key() == tcell.KeyTab {
		w.previewLayoutChoice()
		return
	}
	if w.menu == planPickerMenu && w.mods.plans != nil {
		switch k.Key() {
		case tcell.KeyTab:
			w.choosePlanDestination(w.mods.plans)
			return
		case tcell.KeyCtrlT:
			rows := w.options()
			if w.choice < len(rows) {
				rows[w.choice].choose()
			}
			return
		case tcell.KeyEnter:
			w.previewPlans(w.mods.plans, w.mods.plans.marked)
			return
		}
	}
	if w.menu == dashboardGuide && k.Key() == tcell.KeyCtrlT {
		w.toggleMetricMark()
		return
	}
	if w.menu == starterGuideMenu && k.Key() == tcell.KeyTab {
		w.previewGuideStarter()
		return
	}
	if w.menu == dashboardGuide && k.Key() == tcell.KeyTab {
		w.previewGuideExample()
		return
	}
	if w.markingLibrary() && k.Key() == tcell.KeyTab {
		w.toggleLauncher()
		return
	}
	if w.menu == citationView {
		w.citedKey(k.Key())
		return
	}
	if w.menu == detailsMenu {
		w.providerKey(k)
		return
	}
	if w.menu == workflowMenu && k.Key() == tcell.KeyRune && k.Rune() == ' ' {
		w.toggleWorkflowStep(w.choice)
		return
	}
	if w.menu == queueMenu && w.queueKey(k) {
		return
	}
	if w.menu == "Stage in Chat" {
		w.handoffKey(k)
		return
	}
	if w.menu == "Ask agents" {
		w.questionKey(k)
		return
	}
	if w.menu == "Runs" && k.Key() == tcell.KeyRune && k.Rune() == 'r' {
		w.rerun()
		return
	}
	if w.input != nil {
		if k.Key() == tcell.KeyEnter {
			do, v := w.input, strings.TrimSpace(w.query.text())
			w.menuAt("")
			do(v)
		} else {
			w.query.edit(k)
		}
		return
	}
	if w.reviewingMod() {
		w.reviewModKey(k)
		return
	}
	if w.menu == "Review" && w.proposal.kind == "diff" && w.hunkKey(k) {
		return
	}
	if w.layoutReview() && w.previewKey(k) {
		return
	}
	if w.menu == templateDetailMenu && k.Key() == tcell.KeyCtrlT {
		if d := w.mods.templateDetail; d != nil && d.combined != nil {
			w.previewPackTabs(d.combined)
		}
		return
	}
	if w.menu == workflowDetailMenu || w.menu == stepDetailMenu || w.menu == templateDetailMenu || w.menu == layoutCheckMenu || w.menu == agentStatusMenu || w.menu == "Review" || w.menu == "Shortcuts" {
		switch k.Key() {
		case tcell.KeyUp:
			w.scroll = max(0, w.scroll-1)
		case tcell.KeyDown:
			w.scroll++
		case tcell.KeyPgUp, tcell.KeyPgDn:
			w.page(k.Key())
		case tcell.KeyEnter:
			if w.menu == "Review" && w.proposal.kind != "" {
				w.ask("Apply this proposal once?", w.accept)
			}
		case tcell.KeyRune:
			if k.Rune() == 'd' && w.menu == "Review" {
				w.proposal = proposal{}
				w.menu = ""
			}
		}
		return
	}
	rows := w.options()
	if w.mods.reselect && k.Key() == tcell.KeyEnter {
		w.mods.reselect = false
		w.notice = "Menu changed · review the selection"
		return
	}
	w.mods.reselect = false
	switch k.Key() {
	case tcell.KeyUp:
		w.choice = max(0, w.choice-1)
	case tcell.KeyDown:
		w.choice = min(max(0, len(rows)-1), w.choice+1)
	case tcell.KeyEnter:
		if w.menu == dashboardGuide && len(w.mods.metricMarks) > 0 {
			w.stageDashboardExample("")
		} else if w.choice < len(rows) {
			rows[w.choice].choose()
		}
	default:
		if w.filterMenu() {
			w.query.edit(k)
			w.choice = 0
		}
	}
}
func (w *workspace) paneKey(k *tcell.EventKey) {
	if w.boundKey(k) {
		return
	}
	if w.diagnosticKey(k) {
		return
	}
	key := k.Key()
	d := 0
	if key == tcell.KeyUp {
		d = -1
	} else if key == tcell.KeyDown {
		d = 1
	}
	n := w.active()
	switch n.Pane {
	case "mod":
		if key == tcell.KeyCtrlE {
			if e := w.modNamed(n.Mod); e != nil {
				if e.CLI || e.Disabled {
					w.notice = "Read only · F9 for details"
					return
				}
				w.editMod(*e)
			}
			return
		}
		w.modKey(k)
	case "agent":
		w.agentKey(k)
	case "chat":
		// Legacy terminals send Esc + CR, decoded as Alt+Ctrl+M by tcell.
		legacyReturn := key == tcell.KeyRune && k.Rune() == 'm' && k.Modifiers() == tcell.ModAlt|tcell.ModCtrl
		switch {
		case legacyReturn || key == tcell.KeyCtrlN || key == tcell.KeyEnter && k.Modifiers()&tcell.ModAlt != 0:
			if !w.draft.insert('\n') {
				w.notice = "Message limit · 16,384 characters"
			}
		case key == tcell.KeyEnter:
			w.submit()
		case d != 0:
			if !w.recallPrompt(d) {
				w.draft.vertical(d)
			}
		case key == tcell.KeyRune && len(w.draft.runes) >= inputLimit:
			w.notice = "Message limit · 16,384 characters"
		default:
			w.draft.edit(k)
		}
	case "files":
		if len(w.files) > 0 {
			if key == tcell.KeyEnter {
				w.followFile()
			} else if d != 0 {
				w.file = min(len(w.files)-1, max(0, w.file+d))
				w.preview()
				w.scroll = 0
			}
		}
	case "tools":
		if key == tcell.KeyEnter {
			w.request(w.commands[w.tool])
		} else {
			w.tool = max(0, min(len(w.commands)-1, w.tool+d))
		}
	case "panel":
		s := n.local()
		s.selection = max(0, min(len(n.Items)-1, s.selection+d))
		if key == tcell.KeyEnter {
			if c, ok := w.lookup(n.Items[s.selection].Action); ok && c.Risk != "private" {
				w.request(c)
			}
		}
	case "review":
		if key == tcell.KeyEnter {
			w.menuAt("Review")
		} else {
			n.local().scroll = max(0, n.local().scroll+d)
		}
	default:
		if n.Pane == "source" && w.sourceKey(k) {
			return
		}
		n.local().scroll = max(0, n.local().scroll+d)
	}
}
