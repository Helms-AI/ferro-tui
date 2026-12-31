package studio

import (
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

type providerSetting string

const (
	modelSetting  providerSetting = "Model"
	effortSetting providerSetting = "Reasoning effort"
)

// Keep the initiating provider fixed even if another pane becomes active.
type providerPicker struct {
	id           string
	setting      providerSetting
	fromSettings bool
	reported     []string
}

func (c providerPicker) title() string {
	return string(c.setting) + " · " + agentLabel(c.id)
}

func (w *workspace) providerCommand(id, command, arg string, draft *editor) bool {
	var setting providerSetting
	switch command {
	case "model":
		setting = modelSetting
	case "effort":
		setting = effortSetting
	default:
		return false
	}
	if id == "" || !slices.ContainsFunc(w.agents, func(p agent.Provider) bool { return p.ID == id }) {
		w.notice = "Select an installed agent first"
		return true
	}
	if setting == effortSetting && len(effortChoices(id)) == 0 {
		w.notice = agentLabel(id) + " has no effort control"
		return true
	}
	c := providerPicker{id: id, setting: setting}
	if arg == "" {
		w.openProviderPicker(c)
	} else if !w.applyProviderChoice(c, arg) {
		return true
	}
	draft.set("")
	return true
}

func (w *workspace) openProviderPicker(c providerPicker) {
	w.menuAt(c.title())
	if c.setting == modelSetting {
		// Snapshot the list while the menu is open. Streamed metadata must not
		// change which model a pending Enter or mouse click will select.
		reports := w.reports(c.id)
		addModel := func(model string) {
			if model != "" && model != w.prefs.Models[c.id] && agent.ValidModel(c.id, model) && !slices.Contains(c.reported, model) {
				c.reported = append(c.reported, model)
			}
		}
		for _, turn := range slices.Concat(reports.current, reports.older) {
			d := turn.details
			if d.ProviderID != c.id {
				continue
			}
			addModel(d.Model)
			for _, usage := range d.Models {
				addModel(usage.Model)
			}
		}
	}
	w.choiceProvider = c
	for i, row := range w.options() {
		if row.detail == "Current" {
			w.choice = i
			break
		}
	}
}

func (w *workspace) providerChoices(c providerPicker) []option {
	var rows []option
	add := func(label, value string, selected bool) {
		detail := ""
		if selected {
			detail = "Current"
		}
		rows = append(rows, option{label, detail, func() { w.applyProviderChoice(c, value) }})
	}
	if c.setting == effortSetting {
		for _, effort := range effortChoices(c.id) {
			add(effort, effort, w.prefs.effort(c.id) == effort)
		}
		return rows
	}
	model := w.prefs.Models[c.id]
	if !agent.ValidModel(c.id, model) {
		model = ""
	}
	add("CLI default", "", model == "")
	if model != "" {
		add(model, model, true)
	}
	for _, name := range c.reported {
		rows = append(rows, option{name, "Reported", func() { w.applyProviderChoice(c, name) }})
	}
	return append(rows, option{"Enter model name", "", func() { w.editProviderModel(c, model) }})
}

func (w *workspace) editProviderModel(c providerPicker, value string) {
	w.choiceProvider = providerPicker{}
	w.field(c.title(), func(name string) {
		if !w.applyProviderChoice(c, name) {
			w.editProviderModel(c, name)
		}
	})
	w.query.set(value)
}

func (w *workspace) applyProviderChoice(c providerPicker, value string) bool {
	switch c.setting {
	case modelSetting:
		if strings.EqualFold(value, "default") {
			value = ""
		}
		if !agent.ValidModel(c.id, value) {
			w.notice = "Invalid model name"
			if c.id == "ollama" {
				w.notice = "Invalid local Ollama model"
			}
			return false
		}
		if value == "" {
			delete(w.prefs.Models, c.id)
			value = "CLI default"
		} else {
			w.prefs.Models[c.id] = value
		}
	case effortSetting:
		if strings.EqualFold(value, "xhigh") {
			value = "Extra high"
		}
		choices := effortChoices(c.id)
		i := slices.IndexFunc(choices, func(option string) bool { return strings.EqualFold(option, value) })
		if i < 0 {
			w.notice = "Invalid effort · /effort to choose"
			return false
		}
		value = choices[i]
		if w.prefs.Efforts == nil {
			w.prefs.Efforts = make(map[string]string)
		}
		w.prefs.Efforts[c.id] = value
	default:
		return false
	}
	w.menuAt("")
	if c.fromSettings {
		w.menuAt("Settings")
		for i, row := range w.options() {
			if row.label == string(c.setting) {
				w.choice = i
				break
			}
		}
	}
	w.notice = agentLabel(c.id) + " · " + string(c.setting) + " · " + value
	w.persist()
	return true
}

// Side panes route only local read-only and configuration commands. An
// unrecognized slash command remains editable and never enters provider history.
func (w *workspace) sideCommand(id string, draft *editor, text string) bool {
	if !strings.HasPrefix(text, "/") || text == "/new" {
		return false
	}
	command, arg, _ := strings.Cut(text[1:], " ")
	arg = strings.TrimSpace(arg)
	if w.providerCommand(id, command, arg, draft) {
		return true
	}
	switch {
	case command == "help" && arg == "":
		w.menuAt("Shortcuts")
	case command == "open":
		if !w.openReferences(id, arg) {
			return true
		}
	case command == "find" || command == "prev" || command == "next":
		if !w.navigateChat(command, arg) {
			return true
		}
	case command == "details":
		if arg == "" {
			arg = id
		}
		w.providerDetails(arg)
		if w.menu != detailsMenu {
			return true
		}
	case command == "copy":
		if !w.copyAnswer(id, arg) {
			return true
		}
	default:
		w.notice = "Unknown pane command · /help"
		return true
	}
	draft.set("")
	return true
}
