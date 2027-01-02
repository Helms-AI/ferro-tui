package studio

import (
	"fmt"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
	"maps"
	"slices"
	"strings"
)

type option struct {
	label, detail string
	choose        func()
}

func (w *workspace) menuAt(name string) {
	if w.chat.waiting && !w.readingMenu(name) {
		w.chat.holdQueue("menu changed")
	}
	if name != citationMenu && name != citationView {
		w.links = sourceLinks{}
	}
	if name != copyMenu {
		w.copyBlocks = nil
	}
	if name == "Runs" {
		w.refreshSources()
	}
	w.themeRequest = ""
	if name != themeMenu {
		w.themeChoices = nil
	}
	w.mods.reselect = false
	if w.menu == "Runs" {
		w.runs.held = nil
	}
	w.mods.dependencies = nil
	w.mods.usageTarget = ""
	w.mods.diagnosisBack = nil
	w.mods.repair = linkRepair{}
	w.mods.templates = nil
	w.mods.metricMarks = nil
	w.mods.launcher = modLauncher{}
	w.mods.libraryChoice = nil
	w.mods.library = nil
	w.mods.librarySearch = librarySearch{}
	w.mods.bindingParent = ""
	w.mods.bindingRows = nil
	w.mods.formChoices = nil
	w.mods.starters = starterGuideState{}
	w.mods.shortcutBack = shortcutSearch{}
	w.mods.tables = nil
	w.mods.taskTitle = ""
	w.mods.taskTarget = taskSelection{}
	w.mods.handoff = nil
	w.mods.workflow = nil
	w.mods.pack = nil
	w.mods.templateDetail = nil
	w.mods.workflowDetail = nil
	w.layoutMap = layoutMapSelection{}
	w.mods.plans = nil
	w.mods.contextActions = nil
	if name == "Commands" {
		w.mods.contextActions = w.contextCommands()
	}
	w.menu = name
	w.choiceProvider = providerPicker{}
	w.choice = 0
	w.query.set("")
	w.input = nil
	w.scroll = 0
}
func (w *workspace) pick(id string) {
	if w.prefs.Agent != id {
		if w.busy != "" {
			w.notice = "Finish the task first"
			return
		}
		w.guardChat("Switch to "+agentLabel(id), func() { w.selectProvider(id) })
		return
	}
	w.selectProvider(id)
}

func (w *workspace) selectProvider(id string) {
	if w.prefs.Agent != id {
		w.checkSavedForms(true)
		for _, n := range w.layout.leaves() {
			if n.state != nil {
				n.state.statusForm = nil
			}
		}
		w.draft.set("")
		w.inspector.remember(w.mainReport())
		w.details = agent.Details{}
		if previous := w.inspector.previous[id]; previous != nil {
			w.details = previous.details
		}
		w.history = nil
		w.chat = chatRecovery{}
		w.proposal = proposal{}
		w.edits.pending = nil
		w.attachment = ""
		w.attachmentName = ""
	}
	w.prefs.Agent = id
	w.menu = ""
	w.persist()
}
func (w *workspace) options() []option {
	if w.reviewingMarks() {
		return w.mods.launcher.review
	}
	if c := w.choiceProvider; c.setting != "" && w.menu == c.title() {
		return w.providerChoices(c)
	}
	if w.menu == "Pane bindings" {
		return w.bindingOptions()
	}
	for _, c := range builtins {
		if w.menu == "Bind "+c.Label {
			return w.choicesForPane(c.ID)
		}
	}
	var rows []option
	add := func(name, value string, fn func()) { rows = append(rows, option{name, value, fn}) }
	switch w.menu {
	case themeMenu:
		current := w.currentPalette().ID
		for _, theme := range w.themeChoices {
			detail := ""
			if theme.ID == current {
				detail = "Current"
			}
			if validInstalledThemeID(theme.ID) {
				detail = theme.ID
			}
			add(theme.Name, detail, func() { w.applyTheme(theme.ID) })
		}
		if w.sharedPalette.ID != "" {
			add("Use shared theme", w.sharedPalette.Name, func() { w.applyTheme("") })
		}
		return rows
	case tableSearchMenu:
		return w.tableResults()
	case tableRecordMenu:
		return nil
	case citationMenu:
		for _, l := range w.links.choices {
			add(l.label(), "", func() { w.previewLocation(l) })
		}
		return rows
	case copyMenu:
		for i, block := range w.copyBlocks {
			add(fmt.Sprintf("Block %d", i+1), block.label, func() {
				w.menuAt("")
				w.copyText(block.body)
			})
		}
		return rows
	case savedChats:
		for _, name := range w.chat.savedNames {
			add(name, w.agentName(), func() { w.resumeConversation(name) })
		}
		return rows
	case promptMenu:
		rows = w.promptOptions()
	case queueMenu:
		return w.queueOptions()
	case taskListMenu:
		rows = make([]option, 0, len(w.mods.formChoices))
		for i, row := range w.mods.formChoices {
			if w.mods.taskTarget.priorSearch == nil || w.mods.taskTarget.marks.Contains(i) {
				rows = append(rows, row)
			}
		}
	case templatePackMenu:
		rows = w.packOptions()
	case pausedModsMenu:
		rows = w.pausedOptions()
	case workflowStepMenu, packInsertMenu, dashboardStarterMenu, starterMenu, projectBoardsMenu, handoffMenu, boardChoiceMenu, dashboardUsageMenu, linkHealthMenu, replacementMenu, launcherMenu, dashboardLauncherMenu, packSelectionMenu, workflowLibrary, dashboardLibrary:
		return w.libraryResults()
	case dashboardTemplatesMenu:
		return w.templateOptions()
	case savedLayoutsMenu:
		rows = w.layoutChoices()
	case dependenciesMenu, contributionGuide, menuContributions, shortcutGuide, shortcutSlots, repairMenu, contractGuide, modGuideMenu, starterGuideMenu, formGuide, workflowMenu, designHistoryMenu, projectFilesMenu, taskActionsMenu, tableColumnMenu, tableValueMenu, replyTablesMenu:
		rows = slices.Clone(w.mods.formChoices)
	case planPickerMenu:
		rows = w.planOptions()
	case dashboardGuide:
		return w.dashboardExampleOptions()
	case "Mods":
		add("Create Mod", "Chat", func() { w.createMod("") })
		add(dashboardLibrary, "Search", w.browseSavedDashboards)
		add(workflowLibrary, "Search", w.browseSavedWorkflows)
		add("Open template file", "Preview", w.chooseTemplateFile)
	case "Runs":
		rows = w.runOptions()
	case "Agents":
		if len(w.agents) > 1 {
			add("Compare installed agents", "New view", w.compareAgents)
		}
		for _, provider := range w.agents {
			add(provider.Name, w.agentAction(provider.ID), func() { w.openAgent(provider) })
		}
		if len(w.agents) > 0 && w.canAskAgents() {
			add("Ask selected agents", "Ctrl+K", w.askAgents)
		}
		if w.parallel.prior != nil {
			add("Back to workspace", "Ctrl+X", w.backToWorkspace)
		}
	case "Welcome", "Agent":
		rows = w.providerOptions()
	case "Edit policy":
		rows = w.editPolicyOptions()
	case "Settings":
		rows = w.settingsOptions()
	case "Layout", "Commands":
		original := !w.binding(w.active()).active()
		chat := !w.prefs.Panes["chat"].active()
		for _, name := range slices.Sorted(maps.Keys(w.prefs.Layouts)) {
			add("Open "+name, "Layout", func() { w.openLayoutShortcut(name) })
		}
		if w.priorLayout != nil {
			add("Undo generated layout", "", w.undoDashboard)
		}
		add("Save layout as", "", func() { w.field("Layout name", w.saveAs) })
		add("Reset current preset", "", func() {
			if slices.Contains(spec.Views, w.name) {
				w.prefs.Layouts[w.name] = preset(w.name)
				name := w.name
				w.name = ""
				w.open(name)
				w.persist()
			} else {
				w.notice = "Choose a built-in view first"
			}
		})
		add("Split side by side", "Ctrl+B", func() { w.split("row") })
		add("Split top and bottom", "Ctrl+J", func() { w.split("column") })
		add("Change pane", "Ctrl+O", func() { w.menuAt("Choose pane") })
		add("Move pane forward", "", w.move)
		if len(w.layout.leaves()) > 1 && !w.zoom {
			for _, d := range []string{"left", "right", "above", "below", "swap"} {
				label := "Dock " + d
				if d == "swap" {
					label = "Swap with a pane"
				}
				add(label, "Choose target", func() { w.dockFocused(d) })
			}
		}
		if original && w.active().Pane == "source" {
			for _, a := range []struct {
				label string
				key   rune
			}{{"Pin or unpin source", 'p'}, {"Open file", 'o'}, {"Open beside", 's'}, {"Find in source", '/'}, {"Next match", 'n'}, {"Previous match", 'N'}} {
				add(a.label, string(a.key), func() { w.menuAt(""); w.sourceKey(tcell.NewEventKey(tcell.KeyRune, a.key, 0)) })
			}
		}
		add("Shrink first pane", "Alt −", func() { w.resize(-5) })
		add("Grow first pane", "Alt +", func() { w.resize(5) })
		add("Close pane", "Ctrl+W", w.closePane)
		add("Toggle full size", "Ctrl+F", func() { w.menu = ""; w.zoom = !w.zoom })
		if chat {
			add("Generate a layout", "AI", func() { w.show("chat"); w.draft.set("Design a ferro-ui layout for ") })
		}
		if w.menu == "Commands" {
			if original && w.hasTranscript(w.active()) {
				add("Find in transcript", "Ctrl+S", func() { w.navigateChat("find", "") })
				add("Previous exchange", "Alt+↑", func() { w.navigateChat("prev", "") })
				add("Next exchange", "Alt+↓", func() { w.navigateChat("next", "") })
			}
			if n := w.active(); original && (n.Pane == "chat" || n.Pane == "agent") && n.local().scroll > 0 {
				add("Jump to latest", "Ctrl+End", w.jumpToLatest)
			}
			add("Create Mod", "", func() { w.createMod("") })
			if a := w.mods.contextActions; a != nil {
				rows = append(rows, a.options...)
			}
			add("Manage Mods", "F9", func() { w.menuAt("Mods") })
			add(themeMenu, "", func() { w.previewTheme("", "") })
			add("Settings", "F5", func() { w.menuAt("Settings") })
			add("Recent runs", "F7", func() { w.menuAt("Runs") })
			add("Open agent panes", "F8", w.chooseAgents)
			if w.parallel.prior != nil {
				add("Back to workspace", "Ctrl+X", w.backToWorkspace)
			}
			if len(w.agents) > 0 && w.canAskAgents() {
				add("Ask selected agents", "Ctrl+K", w.askAgents)
			}
			if original && w.active().Pane == "agent" {
				s := w.parallel.session(w.active().Agent)
				if s.cancel == nil && s.failed != nil {
					add("Restore interrupted request", "Ctrl+Y", func() { w.menuAt(""); w.retrySide() })
				}
				if chat && s.cancel == nil && s.failed == nil && len(s.history) > 0 && !s.history[len(s.history)-1].incomplete {
					add("Attach agent answer to Chat", "Ctrl+G", func() { w.menuAt(""); w.stageAgentReply() })
				}
			} else if original && chat && w.chatRetryAvailable() {
				add("Restore interrupted request", "Ctrl+Y", func() { w.menuAt(""); w.retryChat() })
			}
			if chat {
				add("Search prompt history", "Ctrl+R", func() { w.menuAt(promptMenu) })
			}
			if pane := w.active(); original && (pane.Pane == "chat" || pane.Pane == "agent") {
				id := ""
				if pane.Pane == "agent" {
					id = pane.Agent
				}
				if w.latestReply(id) != "" {
					add("Open cited location", "/open", func() { w.menuAt(""); w.openReferences(id, "") })
					add("Copy last reply", "/copy", func() { w.menuAt(""); w.copyAnswer(id, "") })
					add("Copy code block", "/copy code", func() { w.menuAt(""); w.copyAnswer(id, "code") })
				}
			}
			if len(w.agents) > 0 {
				add(detailsMenu, "/details", func() { w.providerDetails("") })
			}
			if chat {
				add("Save Chat locally", "/save-chat", func() { w.saveConversation("") })
				add("Resume saved Chat", "/resume", func() { w.resumeConversation("") })
				if w.canManageQueue() {
					add("Queued follow-ups", "/queue list", func() { w.menuAt(queueMenu) })
				}
				add("Start a new conversation", "", func() { w.guardChat("Start over", w.clear) })
				if original && !w.prefs.Panes["source"].active() {
					add("Attach selected source", "", func() { w.attach("source") })
				}
				if original && !w.prefs.Panes["output"].active() {
					add("Attach last result", "", func() { w.attach("output") })
				}
			}
			review := "Review proposal"
			if w.proposal.kind == "ferro-ui" {
				review = "Preview generated layout"
			}
			add(review, "F6", func() { w.menuAt("Review") })
			if w.edits.undo != nil && w.prefs.Mode != "Read only" && w.busy == "" {
				add("Undo last source edit", w.edits.undo.Path(), w.undoSource)
			}
			for _, c := range w.commands {
				add(c.Label, c.ID, func() { w.menu = ""; w.request(c) })
			}
		}
	case "Open file", "Open beside":
		for _, file := range w.files {
			add(file, "", func() { w.openFile(file, w.menu == "Open beside") })
		}
	case "Choose pane":
		for _, kind := range panes {
			add(title(kind), "", func() { *w.active() = node{Pane: kind}; w.menu = ""; w.scroll = 0; w.remember() })
		}
	}
	rows = w.includeMods(rows)
	if w.filterMenu() && w.query.text() != "" {
		q := strings.ToLower(w.query.text())
		rows = slices.DeleteFunc(rows, func(r option) bool { return !matchesMenuFilter(r.label, r.detail, q) })
	}
	return rows
}
func (w *workspace) filterMenu() bool {
	if w.reviewingMarks() {
		return false
	}
	return (w.menu == dependenciesMenu && len(w.mods.formChoices) > 0) || w.menu == planPickerMenu || w.menu == contributionGuide || w.menu == menuContributions || w.menu == shortcutGuide || w.menu == "Mods" || w.menu == projectFilesMenu || w.menu == replyTablesMenu || w.menu == tableColumnMenu || w.menu == tableValueMenu || w.menu == tableSearchMenu || w.menu == taskListMenu || (w.menu == pausedModsMenu && len(w.mods.pausedRefs) > 0) || w.menu == templatePackMenu || (w.libraryMenu() && len(w.mods.library) > 0) || w.menu == savedLayoutsMenu || w.menu == contractGuide || w.menu == modGuideMenu || w.menu == starterGuideMenu || w.menu == formGuide || w.menu == dashboardGuide || w.menu == "Commands" || w.menu == "Open file" || w.menu == "Open beside" || w.menu == promptMenu
}
func (w *workspace) agentName() string {
	if name := w.provider().Name; name != "" {
		return name
	}
	return "Offline"
}
func (w *workspace) split(axis string) {
	w.menu = ""
	n := w.active()
	backup := *n
	kind := "tools"
	if n.Pane == "tools" {
		kind = "chat"
	}
	n.divide(axis, kind)
	if w.layout.validate(0) != nil {
		*n = backup
		w.notice = "Layout limit reached"
		return
	}
	w.focus++
	w.zoom = false
	w.scroll = 0
	w.remember()
}
func (w *workspace) move() {
	w.menu = ""
	nodes := w.layout.leaves()
	next := (w.focus + 1) % len(nodes)
	a, b := nodes[w.focus], nodes[next]
	*a, *b = *b, *a
	w.focus = next
	w.remember()
}
func (w *workspace) closePane() {
	w.menu = ""
	w.layout.close(w.focus)
	w.focus = min(w.focus, len(w.layout.leaves())-1)
	w.scroll = 0
	w.zoom = false
	w.remember()
}
func (w *workspace) resize(d int)       { w.menu = ""; w.layout.adjust(w.focus, d); w.remember() }
func (w *workspace) saveAs(name string) { w.saveNamedLayout(name, "") }

func (w *workspace) saveNamedLayout(name, request string) {
	if !validLayoutName(name) {
		w.notice = "Use a layout name of 1–40 characters"
		return
	}
	save := func() {
		layout := w.layout.clone()
		if layout.validate(0) != nil {
			w.notice = "Cannot save this layout"
			return
		}
		next := w.prefs
		next.Layouts = maps.Clone(w.prefs.Layouts)
		next.Layouts[name] = layout
		if err := next.save(w.config); err != nil {
			w.notice = "Cannot save layout · Check settings folder"
			return
		}
		w.name, w.prefs = name, next
		w.layoutEdited = false
		if request != "" && w.draft.text() == request {
			w.draft.set("")
		}
		w.notice = "Saved layout · " + name
	}
	if _, exists := w.prefs.Layouts[name]; exists {
		w.ask("Replace layout "+name+"?", save)
	} else {
		save()
	}
}
func (w *workspace) attach(kind string) {
	if kind != "output" && kind != "agent" && kind != "mod" {
		kind = "source"
	}
	if w.binding(w.active()).active() || w.prefs.Panes["chat"].active() || w.prefs.Panes[kind].active() {
		w.notice = "Choose the original pane before sharing"
		return
	}
	if kind == "mod" {
		local, ok := w.localContextFor(kind)
		if !ok {
			return
		}
		item := w.modContext(w.active().Mod)
		if item.body == "" {
			w.notice = "Run an action first"
			return
		}
		if w.attachment != "" {
			w.ask("Replace attached context with "+item.label+"?", func() {
				if w.currentLocal(local) {
					w.attachLocal(item.label, item.body, local)
				}
			})
			return
		}
		w.attachLocal(item.label, item.body, local)
		return
	}
	if kind == "agent" {
		w.stageAgentReply()
		return
	}
	local, ok := w.localContextFor(kind)
	if !ok {
		return
	}
	var body, name string
	if kind == "output" {
		body = w.output
		name = w.resultName
	} else if w.active().Pane == "source" {
		name, body = w.sourceFor(w.active().local())
	} else if len(w.files) > 0 {
		body = w.source
		name = w.files[w.file]
	}
	w.attachLocal(name, body, local)
}
func (w *workspace) attachText(name, body string) {
	if body == "" {
		w.notice = "Nothing to attach"
		return
	}
	w.show("chat")
	w.chat.attached = nil
	w.chat.staged = false
	w.chat.local = localContext{}
	w.attachment = body
	w.attachmentName = name
	w.notice = "Attached · " + name + " · Esc to remove"
}
func (w *workspace) clear() {
	if w.busy != "" {
		w.notice = "Finish the active task first"
		return
	}
	w.details = agent.Details{}
	delete(w.inspector.previous, w.provider().ID)
	w.history = nil
	w.chat = chatRecovery{}
	w.proposal = proposal{}
	w.edits.pending = nil
	w.attachment = ""
	w.attachmentName = ""
	w.draft.set("")
	w.show("chat")
}

const agentStatusMenu = "Agent activity"

func (w *workspace) submit() {
	if w.chat.editing != nil {
		w.submitFollowupEdit()
		return
	}
	if w.chat.priority != nil {
		w.notice = "Stopping reply · Esc to cancel send"
		return
	}
	text := strings.TrimSpace(w.draft.text())
	if name, matched := themeRequest(text); matched {
		w.previewTheme(name, w.draft.text())
		return
	}
	if w.buildChecklistBoard(text) || w.buildSearchableTable(text) || w.browseTables(text) || w.browseTasks(text) || w.buildTaskHandoff(text) || w.stageAgentQuestion(text) {
		return
	}
	if agentStatusQuestion(text) {
		w.menuAt(agentStatusMenu)
		w.draft.set("")
		return
	}
	if isChatMoveUndo(text) {
		w.undoChatMove()
		return
	}
	if w.previewOpenBeside(text) || w.previewChatStack(text) || w.namedChatDock(text) {
		return
	}
	if side, matched := parseChatDock(text); matched {
		if w.active().Pane != "chat" || w.menu != "" || w.confirm != nil || w.pointer.dock != nil {
			w.notice = "Focus the Chat pane first"
			return
		}
		w.dockFocused(side)
		if d := w.pointer.dock; d != nil {
			d.request = w.draft.text()
			d.blocked = d.plan(w).blocked
		}
		return
	}
	if w.previewLayoutRequest(text) || w.stageLayoutRepair(text) || w.inspectLayout(text) || w.stageLayoutImport(text) || w.stageLayoutExport(text) || w.openLayoutRequest(text) {
		return
	}
	if name, matched := parseLayoutSave(text); matched {
		if name == "" {
			w.notice = "Try “Save this workspace as Engineering”"
			return
		}
		request := w.draft.text()
		w.field("Layout name", func(value string) { w.saveNamedLayout(value, request) })
		w.query.set(name)
		return
	}
	if w.modChat(text) {
		return
	}
	if text == "" {
		return
	}
	if !strings.HasPrefix(text, "/") {
		w.send(w.draft.text())
		return
	}
	name, arg, _ := strings.Cut(text[1:], " ")
	arg = strings.TrimSpace(arg)
	if w.providerCommand(w.provider().ID, name, arg, &w.draft) || w.chatCommand(name, arg) {
		return
	}
	if name == "layout" && arg != "" {
		w.send("Design a ferro-ui layout for " + arg)
		return
	}
	if name == "save" {
		w.saveNamedLayout(arg, w.draft.text())
		return
	}
	original := w.draft
	w.draft.set("")
	switch name {
	case "new":
		w.newChat()
	case "help":
		w.menuAt("Shortcuts")
	case "agent":
		if w.busy == "" {
			w.menuAt("Agent")
		}
	case "tools":
		w.show("tools")
	case "layout":
		w.menuAt("Layout")
	case "source", "output":
		w.attach(name)
	case "review":
		w.menuAt("Review")
	case "undo":
		w.undoSource()
	default:
		if c, ok := w.lookup(name); ok {
			w.request(c)
		} else {
			w.draft = original
			w.notice = fmt.Sprintf("Unknown command /%s · Ctrl+P for actions", name)
		}
	}
}

func matchesMenuFilter(label, detail, lowerQuery string) bool {
	return lowerQuery == "" || strings.Contains(strings.ToLower(label+" "+detail), lowerQuery)
}
