package studio

// Chat proposes a selection. Only a choice in Pane bindings changes settings.
func (w *workspace) stageStatusRequest(text string) bool {
	name, matched, err := parseStatusRequest(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if name == "" {
		w.openStatusChoices("", "")
		return true
	}
	const missing = "Choose a local form · F9 to browse"
	e, err := w.uniqueModSource(name, missing)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	current := w.bindingEntry(e.ID, e.Path, 1)
	if current == nil || !current.Current() || !w.openStatusChoices(e.ID, e.Path) {
		w.notice = missing
	}
	return true
}
