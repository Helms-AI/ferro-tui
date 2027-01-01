package studio

// Chat proposes a selection. Only a choice in Pane bindings changes settings.
func (w *workspace) stageStatusRequest(text string) bool {
	if matched, err := parseStatusEdit(text); matched {
		if err != nil {
			w.notice = err.Error()
			return true
		}
		if !w.canPreviewTemplate() {
			return true
		}
		e := w.boundForm(&node{Pane: "status"})
		if e == nil {
			w.notice = "Choose a Status form in F5 → Pane bindings"
		} else if w.openRevision(*e, nil) {
			w.draft.set("")
		}
		return true
	}
	if starter, matched, err := parseStatusCreation(text); matched {
		if err != nil {
			request, _ := statusFormRequest(text)
			if w.startTextWorkflow(request, "status") {
				return true
			}
			w.notice = err.Error()
			return true
		}
		if !w.canPreviewTemplate() {
			return true
		}
		m, err := starterFormDraft(starter)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		if w.previewFormTemplate(m) {
			w.mods.builder.reviewPane = "status"
			w.draft.set("")
		}
		return true
	}
	name, matched, err := parseStatusRequest(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if name == "" {
		if showPaneChoices.MatchString(text) {
			slot, _ := contribution("status")
			w.chooseCurrentBinding(slot)
		} else {
			w.openStatusChoices("", "")
		}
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
