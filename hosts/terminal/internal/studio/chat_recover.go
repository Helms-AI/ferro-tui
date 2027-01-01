package studio

func (w *workspace) recoverManifest(text string) bool {
	name, matched, err := parseRecoverMod(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	e, err := w.uniqueModSource(name, "Choose a registered Mod · F9 to browse")
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.mods.catalogIndex().duplicatePaths[e.Path] {
		w.notice = "Check duplicate registrations in F9"
		return true
	}
	source, err := e.RecoverySource()
	if err != nil {
		w.notice = "No recovery draft available · Check this Mod in F9"
		return true
	}
	if w.openManifest(*e, nil) {
		d := w.mods.edit
		d.buffer.set(source)
		d.buffer.pos = 0
		d.recovery = true
		w.draft.set("")
	}
	return true
}
