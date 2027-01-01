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
	if w.chat.waiting && !readingMenu(name) {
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
	w.mods.reselect = false
	if w.menu == "Runs" {
		w.runs.held = nil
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
	if c := w.choiceProvider; c.setting != "" && w.menu == c.title() {
		return w.providerChoices(c)
	}
	if w.menu == "Pane bindings" {
		return w.bindingOptions()
	}
	for _, c := range builtins {
		if w.menu == "Bind "+c.label {
			return w.choicesForPane(c.id)
		}
	}
	var rows []option
	add := func(name, value string, fn func()) { rows = append(rows, option{name, value, fn}) }
	next := func(list []string, v string) string { return list[(slices.Index(list, v)+1)%len(list)] }
	switch w.menu {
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
	case "Mods":
		add("Create Mod", "Chat", func() { w.createMod("") })
	case "Runs":
		if w.runs.active {
			add(w.busy, "Live", w.showLive)
		}
		for _, item := range w.runs.reports() {
			detail := item.summary()
			if w.staleReport(item) {
				detail = "Stale · " + item.result.Outcome()
			}
			add(item.label, detail, func() { w.showRun(item) })
		}
	case "Agents":
		if len(w.agents) > 1 {
			add("Compare installed agents", "New view", w.compareAgents)
		}
		for _, provider := range w.agents {
			add(provider.Name, w.agentAction(provider.ID), func() { w.openAgent(provider) })
		}
		if len(w.agents) > 0 {
			add("Ask selected agents", "Ctrl+K", w.askAgents)
		}
		if w.parallel.prior != nil {
			add("Back to workspace", "Ctrl+X", w.backToWorkspace)
		}
	case "Welcome", "Agent":
		for _, a := range w.agents {
			detail := "Installed"
			if a.ID == "codex" {
				detail = "Recommended"
			}
			if a.ID == w.prefs.Agent {
				detail = "Current"
			}
			add(a.Name, detail, func() { w.pick(a.ID) })
		}
		add("Offline", "Use tools without AI", func() { w.pick("offline") })
	case "Edit policy":
		add("Review", "Ask before writing", func() { w.setEditPolicy("Review") })
		add("Read only", "No source edits", func() { w.setEditPolicy("Read only") })
		add("Auto edit", "Session only", func() { w.setEditPolicy("Auto edit") })
	case "Settings":
		names := slices.Sorted(maps.Keys(w.prefs.Layouts))
		add("Startup view", w.prefs.Start, func() { w.prefs.Start = next(names, w.prefs.Start); w.persist() })
		add("Theme", w.prefs.palette().Name, func() {
			i := slices.IndexFunc(spec.Themes, func(t palette) bool { return t.ID == w.prefs.Theme })
			w.prefs.Theme = spec.Themes[(i+1)%len(spec.Themes)].ID
			w.persist()
		})
		add("Agent", w.agentName(), func() {
			if w.busy == "" {
				w.agents = agent.Discover()
				w.menuAt("Agent")
			} else {
				w.notice = "Finish the task first"
			}
		})
		add("Edit policy", w.prefs.Mode, w.chooseEditPolicy)
		if id := w.provider().ID; id != "" {
			model := w.configuredModel(id)
			add("Model", model, func() {
				w.openProviderPicker(providerPicker{id: id, setting: modelSetting, fromSettings: true})
			})
			if len(effortChoices(id)) > 0 {
				add("Reasoning effort", w.prefs.effort(id), func() { w.openProviderPicker(providerPicker{id: id, setting: effortSetting, fromSettings: true}) })
			}
		}
		layoutName := w.name
		if layoutName == "" {
			layoutName = "Unsaved"
		}
		add("Manage layout", layoutName, func() { w.menuAt("Layout") })
		add("Pane bindings", "Tools, Output, Dashboard", func() { w.menuAt("Pane bindings") })
		add("Refresh tools", "Scan again", func() { w.refresh(); w.notice = "Tool paths refreshed" })
		if len(w.agents) > 0 {
			add(detailsMenu, "/details", func() { w.providerDetails("") })
		}
	case "Layout", "Commands":
		for _, name := range slices.Sorted(maps.Keys(w.prefs.Layouts)) {
			add("Open "+name, "Layout", func() { w.open(name) })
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
		if w.active().Pane == "source" {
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
		add("Generate a layout", "AI", func() { w.show("chat"); w.draft.set("Design a ferro-ui layout for ") })
		if w.menu == "Commands" {
			if w.hasTranscript(w.active()) {
				add("Find in transcript", "Ctrl+S", func() { w.navigateChat("find", "") })
				add("Previous exchange", "Alt+↑", func() { w.navigateChat("prev", "") })
				add("Next exchange", "Alt+↓", func() { w.navigateChat("next", "") })
			}
			if n := w.active(); (n.Pane == "chat" || n.Pane == "agent") && n.local().scroll > 0 {
				add("Jump to latest", "Ctrl+End", w.jumpToLatest)
			}
			add("Create Mod", "", func() { w.createMod("") })
			add("Manage Mods", "F9", func() { w.menuAt("Mods") })
			add("Settings", "F5", func() { w.menuAt("Settings") })
			add("Recent runs", "F7", func() { w.menuAt("Runs") })
			add("Open agent panes", "F8", w.chooseAgents)
			if w.parallel.prior != nil {
				add("Back to workspace", "Ctrl+X", w.backToWorkspace)
			}
			if len(w.agents) > 0 {
				add("Ask selected agents", "Ctrl+K", w.askAgents)
			}
			if w.active().Pane == "agent" {
				s := w.parallel.session(w.active().Agent)
				if s.cancel == nil && s.failed != nil {
					add("Restore interrupted request", "Ctrl+Y", func() { w.menuAt(""); w.retrySide() })
				}
				if s.cancel == nil && s.failed == nil && len(s.history) > 0 && !s.history[len(s.history)-1].incomplete {
					add("Attach agent answer to Chat", "Ctrl+G", func() { w.menuAt(""); w.stageAgentReply() })
				}
			} else if w.chatRetryAvailable() {
				add("Restore interrupted request", "Ctrl+Y", func() { w.menuAt(""); w.retryChat() })
			}
			add("Search prompt history", "Ctrl+R", func() { w.menuAt(promptMenu) })
			if pane := w.active(); pane.Pane == "chat" || pane.Pane == "agent" {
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
			add("Save Chat locally", "/save-chat", func() { w.saveConversation("") })
			add("Resume saved Chat", "/resume", func() { w.resumeConversation("") })
			if w.canManageQueue() {
				add("Queued follow-ups", "/queue list", func() { w.menuAt(queueMenu) })
			}
			add("Start a new conversation", "", func() { w.guardChat("Start over", w.clear) })
			add("Attach selected source", "", func() { w.attach("source") })
			add("Attach last result", "", func() { w.attach("output") })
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
		rows = slices.DeleteFunc(rows, func(r option) bool { return !strings.Contains(strings.ToLower(r.label+" "+r.detail), q) })
	}
	return rows
}
func (w *workspace) filterMenu() bool {
	return w.menu == "Commands" || w.menu == "Open file" || w.menu == "Open beside" || w.menu == promptMenu
}
func (w *workspace) agentName() string {
	if name := w.provider().Name; name != "" {
		return name
	}
	return "Offline"
}
func (w *workspace) split(axis string) {
	w.menu = ""
	backup := w.layout.clone()
	n := w.active()
	kind := "tools"
	if n.Pane == "tools" {
		kind = "chat"
	}
	n.divide(axis, kind)
	if w.layout.validate(0) != nil {
		w.layout = backup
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
func (w *workspace) resize(d int) { w.menu = ""; w.layout.adjust(w.focus, d); w.remember() }
func (w *workspace) saveAs(name string) {
	if !identifier.MatchString(name) {
		w.notice = "Use a short name without spaces"
		return
	}
	save := func() { w.name = name; w.remember(); w.notice = "Saved layout · " + name }
	if _, exists := w.prefs.Layouts[name]; exists {
		w.ask("Replace layout "+name+"?", save)
	} else {
		save()
	}
}
func (w *workspace) attach(kind string) {
	if w.binding(w.active()).active() {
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
	if kind != "output" {
		kind = "source"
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
	original := w.draft
	w.draft.set("")
	switch name {
	case "save":
		w.saveAs(arg)
	case "load":
		w.open(arg)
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
