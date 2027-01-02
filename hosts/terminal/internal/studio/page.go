package studio

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"slices"
	"strings"
	"time"
)

const shortcuts = `Views
F2  Chat       F3  Project       F4  Tools
F5  Settings   F6  Review        Esc  Back
F7  Recent runs        F8  Agent panes
F9  Mods               /mod new in Chat
F9  Manage a Mod → Enable in Chat
F6  Edit suggested inputs and approve once
Ctrl+P  Find an action or open a saved layout

Mods
↑ ↓ / Enter        Select a field or run an action
← → / Space        Change selection or toggle
Ctrl+E / Ctrl+S    Edit Mod / save and reload
/                  Edit focused dashboard
Ctrl+G / Ctrl+K    Stage result / ask agents

Layout
Tab / Shift+Tab    Focus next / previous pane
Ctrl+B / Ctrl+J    Split right / below
Ctrl+O             Change the focused pane
Ctrl+R             Search prompts in Chat
                   Move other panes forward
Drag title         Dock at an edge or swap in center
Ctrl+P → Dock      Tab to target, Enter to place
Alt + / −          Move the nearest divider
Drag divider       Resize · Esc cancels
Double-click       Balance that split
Ctrl+W / Ctrl+F    Close / maximize pane
/save NAME         Save this arrangement
/load NAME         Open a saved layout
/layout REQUEST    Ask AI to design a layout

Workspace
↑ ↓ / Enter        Select / open
Click an error     Open the source location
r in diagnostics   Toggle the complete output
r in Recent runs   Request a fresh run
PgUp / PgDn        Scroll content
Ctrl+G             Attach source or output
Ctrl+K             Ask selected agents with a preview
Ctrl+Y             Restore interrupted message
Ctrl+T             Check project
Ctrl+X             Back to workspace after comparison
Ctrl+L             Refresh files and tools
Ctrl+U             Clear input
Esc                Cancel task or detach
Ctrl+C             Stop task or quit

Source
p / o / s          Pin / open file / open beside
/                  Find text in this file
n / N              Next / previous matching line

Chat
Enter              Send message
Ctrl+N / Alt+Enter Insert a newline
Alt+B / Alt+F      Move by word
Alt+Backspace / D  Delete word before / after
Ctrl+Z / Alt+Y     Undo / redo typing
@file.ferro:5-12   Preview selected lines
Ctrl+S or /find    Find text in this pane
Alt+↑ / Alt+↓      Previous / next exchange
/prev · /next      Jump by exchange
/open              Preview cited source
↑ ↓                Move within the message
PgUp / PgDn        Scroll chat history
Ctrl+End           Jump to the latest reply
/new               Clear conversation
/check /test       Check project or run tests
/brief             Read a memory briefing
/source /output    Attach once to next prompt
/agent             Select an installed agent
/details           Inspect provider settings and usage
/model · /effort   Configure the current provider
/copy              Copy the last completed reply
/copy code         Choose a code block to copy
/history           Find an earlier prompt
/queue list        Manage follow-ups
/queue pause       Hold follow-ups
/queue resume      Continue after checks
/queue now 2       Confirm sending item 2 now
/save-chat NAME    Save this Chat locally
/resume            Open a saved Chat
/review            Inspect an AI proposal
/undo              Undo the last source edit

Agent panes
F8                 Compare or open an agent
Ctrl+G             Stage completed reply in Chat
Esc                Cancel the focused answer
/new               Clear this agent's thread

Hunks
← / →              Previous / next hunk
Space              Include or exclude this hunk
p                  Toggle resulting file preview
Enter              Confirm selected edits
d                  Discard proposal

Your selected agent can read the workspace.
Only use trusted folders. Chat lives in memory.
F5 → Edit policy enables Auto edit for this session only.
Agent handoffs still need review before editing.`

func (w *workspace) menuBox(p painter) rect {
	width := min(68, p.w-4)
	if w.menu == "Ask agents" || w.menu == "Review" || w.menu == detailsMenu || w.menu == citationView {
		width = min(112, p.w-4)
	}
	y := max(1, min((p.h-14)/3, 6))
	if w.menu == "Review" || w.menu == "Shortcuts" || w.menu == detailsMenu || w.menu == citationView {
		y = 1
	}
	bottom := 3
	if w.menu == themeMenu {
		bottom = 2
	}
	return rect{(p.w - width) / 2, y, width, p.h - y - bottom}
}
func (w *workspace) drawMenu(p painter) {
	if w.menu == layoutMapMenu {
		w.paintLayoutMap(p)
		return
	}
	if w.menu == citationView {
		w.drawCitedSource(p, w.menuBox(p))
		return
	}
	if w.menu == detailsMenu {
		w.drawProviderDetails(p, w.menuBox(p))
		return
	}
	if w.reviewingMod() {
		w.drawChatMod(p, w.menuBox(p))
		return
	}
	if w.layoutReview() {
		w.drawDashboardPreview(p)
		return
	}
	if w.menu == "Review" && w.proposal.kind == "diff" && w.edits.pending != nil {
		w.drawHunks(p)
		return
	}
	r := w.menuBox(p)
	if w.menu == modEditor {
		w.drawModEditor(p, r)
		return
	}
	if w.menu == wizardMenu {
		w.drawWizard(p, r)
		return
	}
	if w.menu == workflowMenu && w.mods.workflow != nil && w.mods.workflow.reader != nil {
		w.mods.workflow.reader.draw(p, r, w.mods.workflow.marked(w.choice))
		return
	}
	if w.menu == diagnosisMenu {
		w.drawDiagnosis(p, r)
		return
	}
	if w.menu == workflowDetailMenu || w.menu == stepDetailMenu {
		w.drawWorkflowDetails(p, r)
		return
	}
	if w.menu == templateDetailMenu {
		w.drawTemplateDetails(p, r)
		return
	}
	if w.menu == layoutCheckMenu {
		w.drawLayoutCheck(p, r)
		return
	}
	if w.menu == agentStatusMenu {
		w.drawAgentStatus(p, r)
		return
	}
	if w.menu == tableRecordMenu {
		w.drawTableRecord(p, r)
		return
	}
	if w.menu == dashboardInspector {
		w.drawDashboardInspector(p, r)
		return
	}
	if w.menu == modProblem {
		w.drawModProblem(p, r)
		return
	}
	if w.menu == modSetup {
		w.drawModActivity(p, r)
		return
	}
	caption := w.menu
	if w.menu == modGroupMenu {
		caption = w.mods.group
	}
	if w.menu == modDetailMenu {
		if e := w.selectedMod(); e != nil && e.Name != "" {
			caption = e.Name
		}
	}
	if w.menu == "Welcome" {
		caption = "Choose your assistant"
	} else if w.menu == "Runs" {
		caption = "Recent runs"
	}
	p.line(r, 0, caption, p.Text, p.Canvas, true)
	if w.menu == "Ask agents" {
		w.drawQuestion(p, r)
		return
	}
	if w.menu == "Stage in Chat" {
		w.drawHandoff(p, r)
		return
	}
	if w.menu == "Runs" {
		w.drawRuns(p, r)
		return
	}
	if w.menu == "Shortcuts" || w.menu == "Review" {
		r.y += 2
		r.h -= 2
		var rows []line
		if w.menu == "Review" {
			rows = w.content(p, r, "review")
		} else {
			for _, section := range strings.Split(shortcuts, "\n") {
				fg := p.Muted
				if !strings.Contains(section, " ") {
					fg = p.Text
				}
				for _, part := range wrap(section, r.w-4) {
					rows = append(rows, line{part, fg, fg == p.Text})
				}
			}
		}
		w.scroll = p.lines(r, rows, w.scroll, false)
		return
	}
	if w.menu == pausedModsMenu && len(w.mods.pausedRefs) == 0 {
		p.line(r, 2, "No paused Mods", p.Text, p.Canvas, true)
		return
	}
	if w.menu == dependenciesMenu && w.mods.dependencies != nil {
		p.line(r, 1, taskRowLabel(w.mods.dependencies.owner.name, r.w-4), p.Muted, p.Canvas, false)
	}
	if w.menu == dependenciesMenu && len(w.mods.formChoices) == 0 {
		p.line(r, 2, "No Mod dependencies", p.Text, p.Canvas, true)
		return
	}
	if w.menu == dashboardUsageMenu && len(w.mods.library) == 0 {
		p.line(r, 2, "No dashboards found", p.Text, p.Canvas, true)
		p.line(r, 4, "Available dashboards only", p.Muted, p.Canvas, false)
		return
	}
	if w.menu == linkHealthMenu && len(w.mods.library) == 0 {
		p.line(r, 2, "No broken links found", p.Text, p.Canvas, true)
		p.line(r, 4, "Available dashboards only", p.Muted, p.Canvas, false)
		return
	}
	if (w.menu == workflowLibrary || w.menu == launcherMenu) && len(w.mods.library) == 0 {
		p.line(r, 2, "No available workflows", p.Text, p.Canvas, true)
		p.line(r, 4, "Try /mod forms in Chat", p.Muted, p.Canvas, false)
		return
	}
	if w.menu == projectBoardsMenu && len(w.mods.library) == 0 {
		title, hint := "No available project boards", "Try “Build a project board”"
		if scope := w.mods.taskTarget.scope; scope != "" {
			title = "No boards with " + strings.ToLower(string(scope))
			hint = "Try “Show project boards”"
		}
		p.line(r, 2, title, p.Text, p.Canvas, true)
		p.line(r, 4, hint, p.Muted, p.Canvas, false)
		return
	}
	if (w.menu == boardChoiceMenu || w.menu == dashboardLibrary || w.menu == dashboardLauncherMenu || w.menu == packSelectionMenu) && len(w.mods.library) == 0 {
		p.line(r, 2, "No available dashboards", p.Text, p.Canvas, true)
		p.line(r, 4, "Try /mod templates in Chat", p.Muted, p.Canvas, false)
		return
	}
	if w.input != nil || w.filterMenu() {
		label := "Search"
		if w.input != nil {
			label = "Value"
			if w.menu == taskEntryMenu {
				label = "Title"
			}
			if w.menu == layoutCopyField {
				label = "Name"
			}
			if w.menu == workflowFileField || w.menu == templateFileField || w.menu == layoutImportField || w.menu == layoutExportField || w.menu == workflowExportField || w.menu == templateExportField || w.menu == packExportField {
				label = "Path"
			}
		}
		if w.menu == taskListMenu {
			p.line(r, 1, w.taskListHint(r.w-4), p.Muted, p.Canvas, false)
		}
		if w.menu == tableSearchMenu && w.mods.tables != nil && w.mods.tables.facetLabel != "" {
			p.line(r, 1, taskRowLabel(w.mods.tables.facetLabel, r.w-4), p.Muted, p.Canvas, false)
		}
		if w.menu == "Mods" {
			p.line(r, 1, "Chat · Show Mod shortcuts", p.Muted, p.Canvas, false)
		}
		if w.menu == planPickerMenu && w.mods.plans != nil {
			p.line(r, 1, fmt.Sprintf("%d marked · In mark order", len(w.mods.plans.marked)), p.Muted, p.Canvas, false)
		}
		if w.menu == dashboardGuide {
			hint := "^T Mark metrics"
			if n := len(w.mods.metricMarks); n > 0 {
				hint = fmt.Sprintf("%d marked · ^T Toggle", n)
			}
			p.line(r, 1, hint, p.Muted, p.Canvas, false)
		}
		if w.markingLibrary() && len(w.mods.launcher.marked) > 0 {
			p.line(r, 1, fmt.Sprintf("%d marked · ^R Review", len(w.mods.launcher.marked)), p.Muted, p.Canvas, false)
		}
		p.entry(rect{r.x, r.y + 2, r.w, 1}, label, w.query, "", true)
		if w.input != nil {
			return
		}
	} else {
		detail := "↑ ↓ Select · Enter Choose"
		if w.mods.bindingRows != nil {
			detail = "Enter to apply across layouts"
		}
		switch w.menu {
		case themeMenu:
			detail = "↑↓ Preview colors"
			p.themeSample(r)
		case queueMenu:
			detail = w.queueStatus()
		case taskActionsMenu:
			detail = taskRowLabel(w.mods.taskTitle, r.w-4)
		case designHistoryMenu:
			detail = "This session · Newest first"
		case workflowMenu:
			detail = "Local preview · Save keeps text"
			if selection := w.mods.workflow; selection != nil && selection.count() > 0 {
				detail = fmt.Sprintf("%d marked · Oldest first", selection.count())
			}
		case dashboardTemplatesMenu:
			detail = "Local preview · Save to install"

		case "Pane bindings":
			if w.choice >= 0 && w.choice < len(builtins) {
				slot := builtins[w.choice]
				detail = "Accepts dashboards"
				if slot.FormSchema > 0 {
					detail = "Accepts dashboards and forms"
				}
				p.line(r, 2, w.paneAvailability(slot), p.Text, p.Canvas, false)
			}
		case "Bind Status":
			detail = "Enter to apply across layouts"
			if w.prefs.Panes["status"].Form != "" {
				detail = "Changing clears form input"
			}
		case modDetailMenu:
			detail = "Chat access and local settings."
		case "Agents":
			detail = "Read only · Ctrl+K Ask together"
		case "Welcome", "Agent":
			detail = "Choice saved on this device."
		case "Settings":
			detail = "Auto edit lasts one session."
			if w.prefs.Mode == "Auto edit" {
				detail = "On restart · " + w.prefs.withoutApproval().Mode
			}
		case "Edit policy":
			detail = "Choose how Chat handles edits."
		case "Layout":
			detail = "Adjust a pane or open a layout."
		}
		if w.reviewingMarks() {
			detail = "←→ Reorder · Tab Remove"
		}
		p.line(r, 1, detail, p.Muted, p.Canvas, false)
	}
	rows := w.options()
	if len(rows) == 0 {
		p.line(r, 4, "No matches", p.Muted, p.Canvas, false)
		return
	}
	r.y += 4
	r.h -= 4
	if w.mods.bindingRows != nil {
		p.listWithPriority(r, rows, w.choice, true, rejectedBinding)
		return
	}
	if w.menu == workflowMenu && w.mods.workflow != nil {
		w.mods.workflow.display.fitVisible(rows, r, w.choice)
	}
	if w.menu == dependenciesMenu || w.menu == planPickerMenu || w.menu == replyTablesMenu || w.menu == tableSearchMenu || w.menu == tableColumnMenu || w.menu == tableValueMenu {
		rows = slices.Clone(rows)
		start := rangeStart(len(rows), w.choice, r.h)
		for i := start; i < min(len(rows), start+r.h); i++ {
			rows[i].detail = taskRowLabel(rows[i].detail, r.w/2)
			rows[i].label = taskRowLabel(rows[i].label, r.w-width(rows[i].detail)-6)
		}
	}
	if w.menu == taskListMenu || w.menu == projectFilesMenu {
		for i := range rows {
			if w.menu == taskListMenu && w.mods.taskTarget.marks != 0 && w.mods.taskTarget.marks.Contains(w.taskIndex(rows[i].label)) {
				rows[i].label = "◆ " + rows[i].label
			}
			rows[i].label = taskRowLabel(rows[i].label, r.w-width(rows[i].detail)-6)
		}
	}
	p.list(r, rows, w.choice, true)
	if w.menu == "Welcome" && len(rows)+3 < r.h {
		p.line(r, len(rows)+1, "Your agent can read this project.", p.Muted, p.Canvas, false)
		p.line(r, len(rows)+2, "Change it anytime in Settings.", p.Muted, p.Canvas, false)
	}
}
func dashboardEditFooter(cols int, direct, offline bool) string {
	extra := "F5 Settings"
	if direct {
		extra = "Ctrl+E Source"
	}
	edit := "/ Edit with Chat"
	if offline {
		edit = "/ Edit locally"
	}
	edit = "? Explain  " + edit
	for _, label := range []string{
		"↑↓ Move  ←→ Tabs  Enter Select  PgUp/PgDn Scroll  " + extra + "  " + edit,
		"↑↓ Move  ←→ Tabs  Enter  " + extra + "  " + edit,
		"↑↓ Move  ←→ Tabs  Enter  " + edit,
		"↑↓  ←→  Enter  " + edit,
		"↑↓ Enter  " + edit,
	} {
		if width(label) <= cols {
			return label
		}
	}
	return edit
}

func (w *workspace) footer(width int) string {
	if d := w.pointer.dock; d != nil {
		return d.hint()
	}
	if d := w.pointer.drag; d != nil {
		return d.hint(width, w.name != "")
	}
	if w.confirm != nil {
		return "y Approve once   n Cancel   PgDn More"
	}
	if w.menu == themeMenu {
		return "Enter Apply   Esc Cancel"
	}
	if w.menu == "" && !w.binding(w.active()).active() && w.active().local().finder != nil {
		if width < 60 {
			return "↑↓ Match   Enter Next   Esc Back"
		}
		return "↑ Previous   ↓ / Enter Next   Esc Return to reading"
	}
	if w.menu == detailsMenu {
		return w.providerHint(width)
	}
	if w.menu == citationView {
		return "↑↓ Scroll   Enter Source   Esc Back"
	}
	if w.menu == modEditor {
		return modEditorFooter(width)
	}
	if w.menu == wizardMenu {
		if hint := w.designFooter(); hint != "" {
			return hint
		}
		if w.mods.wizard.step == 5 {
			return "Enter Create Mod    Esc Back"
		}
		return "Enter Next    Esc Back   Ctrl+C Exit"
	}
	if w.menu == diagnosisMenu {
		if w.diagnosisSource() == nil {
			return "Esc Back"
		}
		if len(w.missingLinks()) > 0 {
			if width < 52 {
				return "r Repair  Enter Manage  Esc Back"
			}
			return "↑↓ Scroll  r Repair links  Enter Manage  Esc Back"
		}
		return "↑↓ Scroll  Enter Manage  Esc Back"
	}
	if w.menu == tableRecordMenu {
		return "↑↓ Scroll  Esc Results"
	}
	if w.menu == tableSearchMenu {
		if width < 50 {
			return "Tab Filter  Enter Read  Esc Back"
		}
		return "↑↓ Select  Tab Filter  Enter Read  Esc Back"
	}
	if w.menu == dashboardInspector {
		keys := "↑↓ Select"
		if w.canAskOutline() {
			keys += "  a Ask"
		}
		if w.outlineSuggestion() != "" {
			keys += "  / Remove…"
		}
		return keys + "  Esc Back"
	}
	if w.menu == workflowDetailMenu {
		return "Enter Open  ↑↓ Scroll  Esc Back"
	}
	if w.menu == stepDetailMenu {
		if d := w.mods.workflowDetail; d != nil && d.reuse {
			return "Ctrl+R Reuse  ↑↓ Scroll  Esc Back"
		} else if d != nil && d.problem == "" {
			return "Enter Add step  ↑↓ Scroll  Esc Back"
		}
		return "↑↓ Scroll  Esc Back"
	}
	if w.menu == templateDetailMenu && w.mods.templateDetail != nil && w.mods.templateDetail.combined != nil {
		if width < 50 {
			return "Ctrl+T Preview tabs  ↑↓ Scroll  Esc"
		}
		return "Ctrl+T Preview tabs   ↑↓ Scroll   Esc Back"
	}
	if w.menu == templateDetailMenu || w.menu == layoutCheckMenu || w.menu == agentStatusMenu || w.menu == modProblem {
		return "↑↓ Scroll   Esc Back"
	}
	if w.menu == modSetup {
		if w.mods.manual {
			return "Esc Background   Ctrl+C Cancel"
		}
		return "d Details   r Rescan   Esc Close"
	}
	if w.menu == "Stage in Chat" {
		if width < 64 {
			return "↑↓ Move  Space Mark  Enter Stage  PgDn"
		}
		return "↑ ↓ Move   Space Toggle   PgUp/PgDn Scroll   Enter Stage   Esc Back"
	}
	if w.menu == "Ask agents" {
		if width < 64 {
			return "Tab Move  Space Mark  Enter Preview"
		}
		return "Tab Move   Space Toggle   Enter Preview   Esc Back"
	}
	if w.reviewingMod() {
		if width < 68 {
			return "Tab Move  Enter Review  Ctrl+D Drop"
		}
		return "Tab Move   ← → Change   Enter Review   Ctrl+D Discard   Esc Back"
	}
	if w.menu == "Review" && w.proposal.kind == "diff" && w.edits.pending != nil {
		return w.edits.pending.footer(width)
	}
	if w.layoutReview() {
		if width < 64 {
			return "Tab Pane  Enter Use  d Drop  Esc Back"
		}
		return "Tab Pane   ↑ ↓ Scroll   Enter Apply   d Discard   Esc Back"
	}
	if w.menu == "Review" && w.proposal.kind != "" {
		return "Enter Apply    d Discard    Esc Back"
	}
	if w.menu == "Welcome" {
		return "↑ ↓ Select   Enter Use   Esc Offline"
	}
	if w.menu == "Review" {
		return "Esc Back"
	}
	if w.menu == "Shortcuts" {
		return "↑ ↓ Scroll    Esc Back"
	}
	if w.menu == queueMenu {
		if width < 64 {
			return "←→ Move  Enter Edit  Ctrl+D Remove"
		}
		return "↑↓ Select   ←→ Reorder   Enter Edit   Ctrl+D Remove   Esc Back"
	}
	if w.libraryMenu() {
		if w.reviewingMarks() {
			if w.menu == packSelectionMenu {
				return "Enter Path  Esc Back"
			}
			return "Enter Preview  Esc Back"
		}
		if !w.libraryMatch() {
			return "Esc Back"
		}
		if w.menu == workflowStepMenu {
			return "Tab Details  Enter Add step  Esc Back"
		}
		if w.menu == packInsertMenu {
			return "Enter Section  Tab New tab  Esc Back"
		}
		if w.menu == dashboardUsageMenu || w.menu == linkHealthMenu {
			return "Enter Diagnose  Esc Back"
		}
		if w.menu == projectBoardsMenu {
			return "Enter Open tasks  Esc Back"
		}
		if (w.menu == starterMenu || w.menu == dashboardStarterMenu) && w.markingLibrary() {
			return "Tab Mark  Enter Preview  Esc Back"
		}
		if w.menu == dashboardStarterMenu || w.menu == starterMenu || w.menu == boardChoiceMenu || w.menu == handoffMenu || w.menu == replacementMenu {
			return "Enter Preview  Esc Back"
		}
		if w.menu == packSelectionMenu {
			return "Tab Mark  Enter Path  Esc Back"
		}
		if w.choosingLauncher() {
			return "Tab Mark  Enter Preview  Esc Back"
		}
		if w.menu == workflowLibrary {
			return "Tab Details  Enter Open  Esc Back"
		}
		return "↑↓ Select  Enter Manage  Esc Back"
	}
	if w.menu == layoutCopyField || w.menu == layoutImportField || w.menu == layoutExportField || w.menu == workflowExportField || w.menu == templateExportField || w.menu == packExportField {
		return "Enter Review   Esc Cancel"
	}
	if w.menu == workflowFileField || w.menu == templateFileField {
		return "Enter Open    Esc Cancel"
	}
	if w.menu == workflowMenu {
		if w.mods.workflow != nil && w.mods.workflow.reader != nil {
			return "↑↓ Scroll  Space Mark  Esc Back"
		}
		if width < 48 {
			return "→ Read  Space Mark  Enter Preview"
		}
		return "→ Read   Space Mark   Enter Preview   Esc Back"
	}
	if w.menu == dashboardTemplatesMenu || w.menu == templatePackMenu {
		if w.menu == templatePackMenu && len(w.options()) == 0 {
			return "Esc Back"
		}
		return "Tab Details  Enter Preview  Esc Back"
	}
	if w.menu == replyTablesMenu || w.menu == designHistoryMenu {
		return "↑↓ Select  Enter Preview  Esc Back"
	}
	if w.menu == projectFilesMenu {
		if w.active().Pane == "files" {
			return "Enter Open file  Esc Back"
		}
		return "Enter Open beside  Esc Back"
	}
	if w.menu == layoutMapMenu {
		return "Tab Next  Shift+Tab Prev  Esc Back"
	}
	if w.menu == dependenciesMenu {
		rows := w.options()
		if len(rows) == 0 {
			return "Esc Back"
		}
		if r, ok := w.selectedRepair(rows); ok {
			if r.canCreate() {
				if width >= 58 {
					return "Ctrl+N New  Ctrl+R Repair  Enter Used by  Esc Back"
				}
				return "^N New  Ctrl+R Repair  Enter Uses  Esc"
			}
			if width >= 52 {
				return "↑↓ Move  Ctrl+R Repair  Enter Used by  Esc Back"
			}
			return "Ctrl+R Repair  Enter Used by  Esc"
		}
		if _, ok := w.selectedDependency(rows); ok {
			if width >= 52 {
				return "↑↓ Move  Tab Inspect  Enter Used by  Esc Back"
			}
			return "Tab Inspect  Enter Used by  Esc"
		}
		return "↑↓ Move  Enter Used by  Esc Back"
	}
	if w.menu == taskListMenu {
		if w.mods.taskTarget.marks != 0 || len(w.options()) > 0 {
			return w.taskHandoffFooter(width)
		}
		if width < 52 {
			return "Tab New task  Enter Actions  Esc Back"
		}
		return "↑↓ Select  Tab New task  Enter Actions  Esc Back"
	}
	if w.menu == taskEntryMenu && w.input != nil {
		return "Enter Preview  Esc Cancel"
	}
	if w.menu == savedLayoutsMenu {
		return "Tab Preview  Enter Open  Esc Back"
	}
	if w.menu == planPickerMenu {
		if w.mods.plans != nil && len(w.mods.plans.marked) > 0 && w.hasPlanDestination() {
			if width < 58 {
				return "^T Mark  Enter New  Tab Add  Esc Back"
			}
			return "Ctrl+T Mark  Enter New board  Tab Add to board  Esc Back"
		}
		return "^T Mark   Enter Preview   Esc Back"
	}
	if w.menu == starterGuideMenu || w.menu == dashboardGuide {
		return "Tab Preview  Enter Draft  Esc Back"
	}
	if w.menu == contributionGuide || w.menu == shortcutSlots || w.menu == contractGuide || w.menu == modGuideMenu || w.menu == formGuide {
		return "↑↓ Select  Enter Draft  Esc Back"
	}
	if w.menu == "Pane bindings" && w.revealTarget() != "" {
		if width < 56 {
			return "Tab Focus  Enter Change  Esc Back"
		}
		return "↑↓ Select   Tab Focus pane   Enter Change   Esc Back"
	}
	if w.menu == "Runs" {
		return w.runsFooter()
	}
	if w.menu != "" {
		if w.input != nil {
			return "Enter Save    Esc Cancel"
		}
		return "↑ ↓ Select    Enter Choose    Esc Back"
	}
	if w.editableDashboard(w.active()) != nil {
		return dashboardEditFooter(width-2, w.active().Pane == "mod", w.provider().ID == "")
	}
	if w.binding(w.active()).active() {
		if e := w.boundForm(w.active()); e != nil {
			if f := w.paintedStatusForm(w.active(), e); f != nil && f.reselect {
				return "↑↓ Select the preview action"
			}
			return "↑↓ Field  ←→ Change  Enter Preview"
		}
		if w.boundDashboard(w.active()) == nil {
			return "F5 Pane bindings"
		}
		return "↑↓ Move  ←→ Tabs  Enter  F5 Settings"
	}
	if w.dashboardEntry(w.active()) != nil {
		if width < 72 {
			return "↑↓ Move  ←→ Tab  Enter  PgUp/PgDn"
		}
		return "↑↓ Move   ←→ Tabs   Enter Select   PgUp/PgDn Scroll   Ctrl+E Edit"
	}
	if w.active().Pane == "mod" {
		return w.formFooter(width)
	}
	if w.active().Pane == "chat" && w.chat.editing != nil {
		if w.chat.inFlight != nil {
			return "Enter Update   Esc Restore"
		}
		return "Enter Send   Esc Restore"
	}
	if w.active().Pane == "agent" {
		if hint := w.completionHint(); hint != "" {
			return hint
		}
		s := w.parallel.session(w.active().Agent)
		if s.cancel != nil {
			return "Esc Stop agent   Tab Next pane"
		}
		if s.failed != nil {
			return "Ctrl+Y Restore    Enter Send"
		}
		if len(s.history) > 0 && !s.history[len(s.history)-1].incomplete {
			if w.parallel.prior != nil {
				if width < 72 {
					return "Ctrl+G To Chat  Ctrl+X Back  Tab Next"
				}
				return "Ctrl+G Stage reply   Ctrl+X Back to workspace   Tab Next   Enter Send"
			}
			if width < 72 {
				return "Ctrl+G To Chat   Tab Next   Enter Send"
			}
			return "Ctrl+G Stage reply in Chat   Ctrl+K Ask together   Tab Next   Enter Send"
		}
		return "Enter Send   Ctrl+N Line   F8 Agents"
	}
	if w.active().Pane == "chat" {
		if hint := w.completionHint(); hint != "" {
			return hint
		}
	}
	if w.busy != "" {
		if w.runs.browsing && w.active().Pane == "output" {
			if w.hasDiagnostics() {
				return "F7 Live  Enter Open  Ctrl+G Attach"
			}
			return "Past run   F7 Live   Esc Stop task"
		}
		if w.active().Pane == "chat" && w.chat.inFlight != nil {
			if len(w.chat.queue) > 0 {
				return "Esc Stop   Ctrl+Y Edit   Enter Queue"
			}
			return "Esc Stop   Enter Queue follow-up"
		}
		return "Esc Stop task    Tab Switch pane"
	}
	if w.active().Pane == "chat" && w.chatRetryAvailable() {
		return "Ctrl+Y Restore    Enter Send"
	}
	if w.proposal.kind != "" {
		return "F6 Review proposal    Tab Switch pane"
	}
	hint := "Tab Next pane"
	switch w.active().Pane {
	case "chat":
		hint = "Enter Send   Ctrl+N Line   Tab Next"
		if w.provider().ID == "" {
			hint = "F5 Agent    Tab Next pane"
		}
	case "tools", "panel":
		id := w.commands[w.tool].ID
		if n := w.active(); n.Pane == "panel" {
			id = n.Items[n.local().selection].Action
		}
		if c, ok := w.lookup(id); ok {
			if !w.ready[c.ID] {
				hint = "Unavailable · Run ferro-tui setup"
			} else {
				prefix := "Enter Run "
				if c.Risk != "inspect" {
					prefix = "Enter Review "
				}
				for _, arg := range c.Args {
					if arg == "@query" || arg == "@image" {
						prefix = "Enter Set input · "
					}
				}
				hint = prefix + fit(c.Label, width-2-len(prefix))
				if n := w.active(); n.Pane == "panel" && strings.EqualFold(strings.TrimSpace(n.Items[n.local().selection].Label), c.Label) {
					hint = strings.TrimSpace(prefix)
				}
			}
		} else {
			hint = "↑ ↓ Select    Tab Next"
		}
	case "files":
		hint = "↑ ↓ Select    Enter Open    Tab Next"
	case "source":
		hint = "/ Find   p Pin   o Open   s Beside"
		if w.active().local().pinned != "" {
			hint = "/ Find   p Unpin   o Open   s Beside"
		}
		if width >= 82 {
			hint += "   n/N Matches   Ctrl+G Attach"
		}
	case "output":
		hint = "↑ ↓ Scroll   Ctrl+G Attach   Tab Next"
		if w.hasDiagnostics() {
			hint = "↑ ↓ Select  Enter Open  Ctrl+G Attach"
			if width >= 64 && len(w.agents) > 0 {
				hint += "   Ctrl+K Ask agents"
			}
		}
	}
	for _, more := range []string{"    Ctrl+P Actions", "    F1 Help", "    Ctrl+C Quit"} {
		if len(hint+more)+3 <= width {
			hint += more
		}
	}
	return hint
}

type headerTab struct {
	x           int
	key         tcell.Key
	name, label string
}

func headerTabs(cols int) []headerTab {
	x, gap := 12, 3
	if cols < 72 {
		x, gap = 10, 2
	}
	tabs := make([]headerTab, 0, 8)
	add := func(key tcell.Key, name string) {
		label := fmt.Sprintf("F%d %s", key-tcell.KeyF1+1, name)
		tabs = append(tabs, headerTab{x, key, name, label})
		x += width(label) + gap
	}
	for _, v := range viewCatalog {
		if slices.Contains(spec.Views, v.name) {
			add(v.key, v.name)
		}
	}
	if cols >= 72 {
		add(tcell.KeyF5, "Settings")
	}
	if cols >= 110 {
		add(tcell.KeyF6, "Review")
		add(tcell.KeyF7, "Runs")
		add(tcell.KeyF8, "Agents")
	}
	if cols >= 121 {
		add(tcell.KeyF9, "Mods")
	}
	return tabs
}

func (w *workspace) paint(s tcell.Screen) {
	width, height := s.Size()
	p := painter{s, w.displayPalette(), width, height}
	s.HideCursor()
	s.SetStyle(style(p.Text, p.Canvas, false))
	s.Fill(' ', style(p.Text, p.Canvas, false))
	if width < 40 || height < 14 {
		w.pointer.cancel()
		w.frame = layoutFrame{}
		p.text(0, 0, width, "Resize to 40 × 14", p.Text, p.Canvas, false)
		s.Show()
		return
	}
	if w.menu == builderMenu && w.confirm == nil {
		w.drawBuilder(p)
		s.Show()
		return
	}
	p.text(1, 0, 9, "› Ferro", p.Text, p.Canvas, true)
	end := 0
	for _, tab := range w.header(width) {
		fg := p.Muted
		active := w.menu == modGroupMenu && w.mods.group == tab.name || w.menu == tab.name || w.menu == "" && w.name == tab.name
		if active {
			fg = p.Text
			if width >= 72 && w.menu == "" {
				p.text(tab.x, 1, lenCells(tab.label), strings.Repeat("━", lenCells(tab.label)), p.Accent, p.Canvas, true)
			}
		}
		p.text(tab.x, 0, lenCells(tab.label), tab.label, fg, p.Canvas, active)
		end = tab.x + lenCells(tab.label)
	}
	if w.prefs.Mode == "Auto edit" && w.provider().ID != "" {
		label := "Auto edit · Session only"
		if width >= 72 && w.menu != "Settings" && w.menu != "Edit policy" {
			if width-end < len([]rune(label))+4 {
				label = "Auto edit"
			}
			size := len([]rune(label))
			p.text(width-size-2, 0, size, label, p.Warning, p.Canvas, true)
		} else if w.menu == "" {
			p.text(1, 1, width-12, label, p.Warning, p.Canvas, true)
		}
	} else if width >= 72 {
		mode := w.prefs.Mode
		if width >= 110 && mode == "Review" {
			mode = "Ask to edit"
		}
		if w.provider().ID == "" {
			mode = "Offline"
		}
		if width-end > len(mode)+4 {
			p.text(width-len(mode)-2, 0, len(mode), mode, p.Muted, p.Canvas, false)
		}
	}
	msg := w.notice
	tone := p.Muted
	if w.busy != "" && (w.menu != modEditor || msg == "") {
		if ctx := w.chat.ctx; ctx != nil {
			msg = progressLabel(w.busy, w.activity, ctx.Err() != nil, w.started, width-4)
		} else {
			msg = fmt.Sprintf("Working · %s · %s", w.busy, time.Since(w.started).Round(time.Second))
		}
		tone = p.Warning
		if (w.runs.browsing || w.chat.ctx != nil) && w.notice != "" && w.menu == "" {
			msg = fit(msg, width-4) + "\n" + w.notice
		}
	}
	if w.menu == layoutMapMenu || w.menu == templateDetailMenu || w.menu == layoutCheckMenu || w.menu == diagnosisMenu || w.menu == agentStatusMenu {
		// The view already shows live phases. Keep task names and prior notices out of it.
		msg = ""
	}
	if w.menu == "Runs" {
		// Leave room for the live row and five reports at 40 × 14.
		msg = fit(msg, width-4)
	}
	if w.confirm != nil {
		w.pointer.cancel()
		// A send may open a comparison. Keep the current size with no active hit targets.
		w.frame = layoutFrame{area: rect{0, 2, width, height - 4}}
		area := rect{0, 4, width, height - 6}
		title := "Confirm action"
		if w.approval == sendApproval {
			title = "Preview shared request"
		}
		p.line(rect{0, 2, width, 1}, 0, title, p.Warning, p.Canvas, true)
		var lines []line
		for _, text := range wrap(w.question, width-4) {
			lines = append(lines, line{text, p.Text, false})
		}
		w.approvalScroll = p.lines(area, lines, w.approvalScroll, false)
		keys := "y Approve once    n Cancel"
		if w.approval == sendApproval {
			keys = "y Send    n Back"
			if len(lines) > area.h {
				keys += "    PgUp/PgDn Scroll"
			}
		} else if w.approval == modAccessApproval {
			keys = "y Enable in Chat    n Cancel"
			if len(lines) > area.h {
				keys = "y Enable in Chat  n Cancel  PgDn More"
			}
		} else if w.approval == policyApproval {
			keys = "y Allow this session    n Cancel"
		} else if len(lines) > area.h {
			keys = w.footer(width)
		}
		p.fill(rect{0, height - 1, width, 1}, p.Rail)
		p.text(1, height-1, width-2, keys, p.Text, p.Rail, false)
		s.Show()
		return
	}
	messages := wrap(msg, width-4)
	if w.menu != "" && w.menu != modEditor && len(messages) > 1 {
		messages = []string{fit(clean(msg), width-4)}
	}
	if len(messages) > height-11 {
		messages = messages[:height-11]
	}
	r := rect{0, 2, width, height - 3 - len(messages)}
	if w.frame.area != r || w.zoom || w.menu != "" {
		w.pointer.cancel()
	}
	w.frame = layoutFrame{area: r}
	if w.menu != "" {
		w.drawMenu(p)
	} else {
		p.fill(r, p.Canvas)
		if w.zoom {
			w.frame.panes = []tile{{r, w.focus, w.active()}}
		} else {
			w.frame.place(&w.layout, r, w.focus, 0)
		}
		tiles := w.frame.panes
		if total := len(w.layout.leaves()); len(tiles) < total {
			indicator := fmt.Sprintf("%d / %d", w.focus+1, total)
			p.text(width-len(indicator)-2, 1, len(indicator), indicator, p.Muted, p.Canvas, false)
		}
		for _, d := range w.frame.dividers {
			p.drawDivider(d, w.pointer.drag != nil && w.pointer.drag.owner == d.owner)
		}
		for _, t := range tiles {
			w.drawTile(p, t)
			w.pointer.dock.draw(p, t)
		}
	}
	for i, m := range messages {
		p.fill(rect{0, height - 1 - len(messages) + i, width, 1}, p.Canvas)
		p.text(2, height-1-len(messages)+i, width-4, m, tone, p.Canvas, false)
	}
	p.fill(rect{0, height - 1, width, 1}, p.Rail)
	p.text(1, height-1, width-2, w.footer(width), p.Muted, p.Rail, false)
	s.Show()
}
func (w *workspace) mouse(s tcell.Screen, e *tcell.EventMouse) {
	if w.trackPointer(e) || w.confirm != nil {
		return
	}
	x, y := e.Position()
	width, height := s.Size()
	if width < 40 || height < 14 {
		return
	}
	click := e.Buttons()&tcell.Button1 != 0
	direction := tcell.KeyUp
	if e.Buttons()&tcell.WheelDown != 0 {
		direction = tcell.KeyDown
	} else if !click && e.Buttons()&tcell.WheelUp == 0 {
		return
	}
	if w.menu == builderMenu {
		w.builderMouse(width, height, x, y, click, direction)
		return
	}
	if y == 0 && click && w.menu != "Welcome" {
		for _, tab := range w.header(width) {
			if x >= tab.x && x < tab.x+lenCells(tab.label) {
				w.key(tcell.NewEventKey(tab.key, 0, 0))
				return
			}
		}
		return
	}
	if w.menu != "" {
		if !click {
			w.key(tcell.NewEventKey(direction, 0, 0))
			return
		}
		r := w.menuBox(painter{s, w.displayPalette(), width, height})
		if w.menu == workflowMenu && w.mods.workflow != nil && w.mods.workflow.reader != nil {
			return
		}
		if w.menu == modEditor {
			w.clickModEditor(r, x, y)
			return
		}
		if w.menu == "Ask agents" {
			w.questionClick(r, x, y)
			return
		}
		if w.menu == "Stage in Chat" {
			if x >= r.x && x < r.x+r.w {
				w.toggleHandoff(y - r.y - 2)
			}
			return
		}
		rows := w.options()
		idx := rangeStart(len(rows), w.choice, r.h-4) + y - r.y - 4
		if y >= r.y+4 && y < r.y+r.h && x >= r.x && x < r.x+r.w && idx >= 0 && idx < len(rows) {
			w.choice = idx
			if w.menu == workflowMenu && x >= r.x+2 && x < r.x+5 {
				w.toggleWorkflowStep(idx)
				return
			}
			rows[idx].choose()
		}
		return
	}
	for _, t := range w.frame.panes {
		if x < t.x || y < t.y || x >= t.x+t.w || y >= t.y+t.h {
			continue
		}
		if w.focus != t.index {
			w.focus = t.index
			w.scroll = 0
		}
		if w.binding(t.pane).active() {
			if e := w.boundForm(t.pane); e != nil {
				if click {
					w.clickStatusForm(t, e, y-t.y-2)
				} else {
					w.statusFormKey(t.pane, e, tcell.NewEventKey(direction, 0, 0))
				}
			} else if e := w.boundDashboard(t.pane); e != nil {
				if click {
					w.dashboardAction(e, t.pane.dashboardFor(e).click(x-t.x, y-t.y-2))
				} else {
					w.dashboardKey(t.pane, e, dashboardWheel(direction))
				}
			}
			return
		}
		if !click {
			if w.dashboardEntry(t.pane) != nil {
				w.modKey(dashboardWheel(direction))
				return
			}
			if t.pane.Pane == "chat" || t.pane.Pane == "agent" {
				d := 1
				if direction == tcell.KeyDown {
					d = -1
				}
				st := t.pane.local()
				st.scroll = max(0, st.scroll+d)
				return
			}
			w.paneKey(tcell.NewEventKey(direction, 0, 0))
			return
		}
		row := y - t.y - 2
		if row < 0 {
			return
		}
		switch t.pane.Pane {
		case "chat", "agent":
			state := t.pane.local()
			if state.finder == nil {
				for _, hit := range state.citations {
					if y == hit.y && x >= hit.x && x < hit.end {
						w.previewLocation(hit.projectLocation)
						return
					}
				}
			}
		case "mod":
			if e := w.dashboardEntry(t.pane); e != nil {
				if e.Supports(w.provider().ID) {
					w.dashboardAction(e, t.pane.dashboardFor(e).click(x-t.x, row))
				}
				return
			}
			w.clickMod(t, row)
		case "files":
			i := rangeStart(len(w.files), w.file, t.h-2) + row
			if i < len(w.files) {
				w.file = i
				w.preview()
			}
		case "tools":
			if i, ok := w.toolsSnapshot().hit(rect{t.x, t.y + 2, t.w, t.h - 2}, row); ok {
				w.tool = i
			}
		case "output":
			w.clickDiagnostic(t, row)
		case "panel":
			w.selectPanel(t.pane, row, t.h-2)
		}
		return
	}
}

func (w *workspace) taskHandoffFooter(cols int) string {
	handoff := "^R Handoff"
	if w.availablePaneCounts()[formSchema] > 0 {
		handoff += "  ^O Workflow"
	}
	actions, compact := handoff, handoff
	if _, err := w.questionTargets(nil); err == nil && w.canAskAboutTasks(w.mods.taskTarget) {
		target := "results"
		if w.mods.taskTarget.marks != 0 {
			target = "marks"
		}
		full := "Tab New task  ^K Ask about " + target + "  ^L Plan  " + handoff + "  Enter Actions  Esc Back"
		if len(full)+2 <= cols {
			return full
		}
		actions = "^K Ask  ^L Plan  " + handoff
		compact = "^K Ask  " + handoff
	}
	const newTask = "Tab New task  "
	for _, suffix := range []string{"  Enter Actions  Esc Back", "  Enter Actions  Esc", "  Esc"} {
		if len(newTask)+len(actions)+len(suffix)+2 <= cols {
			return newTask + actions + suffix
		}
	}
	for _, short := range []string{actions, compact, "^R Handoff"} {
		if len(short)+len("  Esc")+2 <= cols {
			return short + "  Esc"
		}
	}
	return "Esc"
}
