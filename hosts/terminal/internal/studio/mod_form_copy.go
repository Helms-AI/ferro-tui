package studio

func (w *workspace) copyFormFrom(source, name string) bool {
	if !w.canPreviewTemplate() {
		return false
	}
	e, err := w.uniqueModSource(source, "Choose a saved form · F9 to browse")
	if err != nil {
		w.notice = err.Error()
		return false
	}
	if !e.Supports(w.provider().ID) {
		w.notice = "Form unavailable for this agent"
		return false
	}
	if !w.availableCopyName(name) {
		return false
	}
	m, err := e.FormTemplate(name)
	if err != nil {
		w.notice = err.Error()
		return false
	}
	if !w.previewFormTemplate(m) {
		w.notice = "Cannot preview this form"
		return false
	}
	return true
}
