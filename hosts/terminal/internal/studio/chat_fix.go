package studio

func (w *workspace) fixManifest(name string) {
	e, err := w.uniqueModSource(name, "Choose a registered Mod · F9 to browse")
	if err != nil {
		w.notice = err.Error()
		return
	}
	if e.Disabled || e.CLI || w.mods.catalogIndex().duplicatePaths[e.Path] {
		w.notice = "Check this Mod in F9"
		return
	}
	issue := e.JSONLocation()
	if issue == nil {
		w.notice = "No JSON error found · F9 for Mod details"
		return
	}
	if w.openManifest(*e, issue) {
		w.draft.set("")
	}
}
