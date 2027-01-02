package studio

// An explicit form request can use the local field editor even when no
// provider is connected. Command Mods stay outside this editing path.
func (w *workspace) editSavedForm(name string) {
	if !w.canPreviewTemplate() {
		return
	}
	const missing = "Choose a saved render-only form · F9 to browse"
	if name == "" {
		for _, entry := range w.mods.entries {
			if entry.SchemaVersion != 1 || !canRevise(entry) {
				continue
			}
			if name != "" {
				w.notice = "Specify a form name or ID · F9 to browse"
				return
			}
			name = entry.ID
		}
	}
	e, err := w.uniqueModSource(name, missing)
	if err != nil {
		w.notice = err.Error()
		return
	}
	if e.SchemaVersion != 1 || !canRevise(*e) {
		w.notice = missing
		return
	}
	if w.openRevision(*e, nil) {
		w.draft.set("")
	}
}
