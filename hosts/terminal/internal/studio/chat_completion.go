package studio

import (
	"slices"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

type completionState struct {
	query           string
	start, selected int
	hidden          bool
}

var chatCommands = []option{
	{label: "/help", detail: "Keyboard shortcuts"},
	{label: "/history", detail: "Search past prompts"},
	{label: "/find", detail: "Find in conversation"},
	{label: "/prev", detail: "Previous exchange"},
	{label: "/mod build", detail: "Design a live form with Chat"},
	{label: "/mod new", detail: "Create a Mod"},
	{label: "/mods", detail: "Browse installed Mods"},
	{label: "/tools", detail: "Open tools"},
	{label: "/agent", detail: "Choose an assistant"},
	{label: "/details", detail: "Show agent details"},
	{label: "/model", detail: "Choose a model"},
	{label: "/effort", detail: "Choose reasoning effort"},
	{label: "/copy", detail: "Copy the last reply or code"},
	{label: "/new", detail: "Clear this conversation"},
	{label: "/next", detail: "Next exchange"},
	{label: "/queue", detail: "Manage follow-ups"},
	{label: "/source", detail: "Attach selected source"},
	{label: "/output", detail: "Attach latest output"},
	{label: "/open", detail: "Open cited source"},
	{label: "/layout", detail: "Arrange this workspace"},
	{label: "/review", detail: "Review proposed changes"},
	{label: "/undo", detail: "Undo a source edit"},
	{label: "/save-chat", detail: "Save this conversation"},
	{label: "/resume", detail: "Resume a conversation"},
	{label: "/save", detail: "Save workspace layout"},
	{label: "/load", detail: "Open a saved layout"},
}

func (w *workspace) commandChoices(query string) []option {
	var rows []option
	add := func(row option) {
		if strings.HasPrefix(strings.ToLower(row.label), query) {
			rows = append(rows, row)
		}
	}
	id := w.provider().ID
	if w.canManageQueue() && strings.HasPrefix(query, "/queue") {
		add(option{label: "/queue list", detail: "Manage queued messages"})
		if w.chat.held {
			add(option{label: "/queue resume", detail: "Continue queued messages"})
		} else {
			add(option{label: "/queue pause", detail: "Hold queued messages"})
		}
		add(option{label: "/queue now", detail: "Choose a message number"})
	}
	for _, row := range chatCommands {
		if row.label == "/model" && id == "" || row.label == "/effort" && len(effortChoices(id)) == 0 {
			continue
		}
		add(row)
	}
	if strings.HasPrefix(modGuideCommand, query) && w.modGuideRequest(modGuideCommand) {
		add(option{label: modGuideCommand, detail: "Browse Mod commands"})
	}
	if strings.HasPrefix(contractCommand, query) && w.contractRequest(contractCommand) {
		add(option{label: contractCommand, detail: "Browse Mod contracts"})
	}
	const workflowsCommand = "/mod workflows"
	if strings.HasPrefix(workflowsCommand, query) && w.workflowLibraryRequest(workflowsCommand) {
		add(option{label: workflowsCommand, detail: "Browse saved workflows"})
	}
	if strings.HasPrefix(dashboardTemplatesCommand, query) && w.modByName("templates") == nil {
		add(option{label: dashboardTemplatesCommand, detail: "Preview dashboard templates"})
	}
	if strings.HasPrefix(formGuideCommand, query) && w.modByName("forms") == nil {
		add(option{label: formGuideCommand, detail: "Browse local forms"})
	}
	if strings.HasPrefix(dashboardCommand, query) && w.modByName("capabilities") == nil {
		add(option{label: dashboardCommand, detail: "Browse dashboard examples"})
	}
	for _, c := range w.commands {
		if c.Risk != "private" && c.Risk != "mod" {
			add(option{label: "/" + c.ID, detail: c.Label})
		}
	}
	for _, e := range w.mods.entries {
		if e.Disabled || e.Problem != "" || e.ID == "" {
			continue
		}
		label := "/mod " + e.ID
		if strings.HasPrefix(label, query) || strings.HasPrefix("/"+e.ID, query) || strings.HasPrefix("/mod "+strings.ToLower(e.Name), query) {
			rows = append(rows, option{label: label, detail: "Open " + e.Name})
		}
	}
	return rows
}

// Return only the token touching the caret. Replacing it must leave adjacent
// prose, punctuation and the rest of a pasted multi-line draft intact.
func (e editor) completionRange() (int, int) {
	for _, ref := range fileRefs(e.runes) {
		if e.pos > ref.start && e.pos <= ref.end && ref.selector == "" {
			return ref.start, ref.end
		}
	}
	start := 0
	for start < e.pos && unicode.IsSpace(e.runes[start]) {
		start++
	}
	if start >= e.pos || e.runes[start] != '/' {
		return 0, 0
	}
	end := start
	for end < len(e.runes) && !unicode.IsSpace(e.runes[end]) {
		end++
	}
	if end < len(e.runes) && e.runes[end] == ' ' && (string(e.runes[start:end]) == "/mod" || string(e.runes[start:end]) == "/queue") {
		end++
		for end < len(e.runes) && !unicode.IsSpace(e.runes[end]) {
			end++
		}
	}
	if e.pos > end {
		return 0, 0
	}
	return start, end
}

type completionTarget struct {
	draft            *editor
	state            *completionState
	selected         *map[string]sourceStamp
	side, hasHistory bool
}

func (w *workspace) completionTarget() completionTarget {
	if pane := w.active(); pane.Pane == "agent" {
		s := w.parallel.session(pane.Agent)
		return completionTarget{&s.draft, &s.completion, &s.fileStamps, true, len(s.history) > 0}
	}
	return completionTarget{&w.draft, &w.completion, &w.chat.files, false, len(w.history) > 0}
}

func (w *workspace) completions() ([]option, int) {
	target := w.completionTarget()
	e, c := target.draft, target.state
	start, end := e.completionRange()
	if start == end || target.side && e.runes[start] != '@' {
		*c = completionState{}
		return nil, 0
	}
	query := string(e.runes[start:e.pos])
	if query != c.query || start != c.start {
		*c = completionState{query: query, start: start}
	}
	if c.hidden {
		return nil, 0
	}
	exact := query
	var rows []option
	if query[0] == '/' {
		rows = w.commandChoices(strings.ToLower(query))
	} else {
		exact = strings.Trim(query[1:], "\"")
		filter := strings.ToLower(exact)
		for _, path := range w.files {
			if strings.Contains(strings.ToLower(path), filter) && clean(path) == path {
				rows = append(rows, option{label: path})
			}
		}
	}
	for i, row := range rows {
		if row.label == exact {
			rows[0], rows[i] = rows[i], rows[0]
			break
		}
	}
	if c.selected >= len(rows) {
		c.selected = 0
	}
	return rows, end
}

func (w *workspace) completeKey(k *tcell.EventKey) bool {
	target := w.completionTarget()
	e, c := target.draft, target.state
	switch k.Key() {
	case tcell.KeyUp, tcell.KeyDown, tcell.KeyTab, tcell.KeyEscape:
	default:
		if k.Key() == tcell.KeyRune && k.Rune() == '@' && (e.pos == 0 || unicode.IsSpace(e.runes[e.pos-1])) {
			w.refreshSources()
		}
		*c = completionState{}
		return false
	}
	rows, end := w.completions()
	if end == 0 {
		return false
	}
	if k.Key() == tcell.KeyEscape {
		c.hidden = true
		return true
	}
	if len(rows) == 0 {
		return true
	}
	switch k.Key() {
	case tcell.KeyDown:
		c.selected = (c.selected + 1) % len(rows)
	case tcell.KeyUp:
		c.selected = (c.selected + len(rows) - 1) % len(rows)
	case tcell.KeyTab:
		label := rows[c.selected].label
		replacement := label
		file := c.query[0] == '@'
		if file {
			replacement = fileMention(label)
		}
		if end == len(e.runes) {
			replacement += " "
		}
		chars := []rune(replacement)
		if len(e.runes)-(end-c.start)+len(chars) > inputLimit {
			w.notice = "Message limit · 16,384 characters"
			return true
		}
		if file && !w.selectChatFile(label, target.selected) {
			return true
		}
		e.checkpoint()
		e.runes = slices.Replace(e.runes, c.start, end, chars...)
		e.pos, e.goal = c.start+len(chars), 0
		e.alignCaret()
		c.query, c.hidden = replacement, true
	}
	return true
}

func (w *workspace) completionHint() string {
	rows, end := w.completions()
	if end == 0 {
		return ""
	}
	if len(rows) == 0 {
		return "Keep typing   Esc Hide"
	}
	return "↑↓ Choose   Tab Fill   Esc Hide"
}

func (w *workspace) drawCompletions(p painter, r rect, focused bool) int {
	if !focused || w.menu != "" || w.confirm != nil || r.h <= 0 || w.active().local().finder != nil {
		return 0
	}
	rows, end := w.completions()
	if end == 0 {
		return 0
	}
	if len(rows) == 0 {
		hint := "No matching command"
		if w.completionTarget().state.query[0] == '@' {
			hint = "No matching .ferro file"
		}
		p.line(r, r.h-1, hint, p.Muted, p.Canvas, false)
		return 1
	}
	used := min(r.h, len(rows))
	if w.completionTarget().hasHistory {
		used = min(used, max(3, (r.h+1)/2))
	}
	list := rect{r.x, r.y + r.h - used, r.w, used}
	p.list(list, rows, w.completionTarget().state.selected, true)
	return used
}
