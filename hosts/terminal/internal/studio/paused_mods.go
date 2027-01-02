package studio

const pausedModsMenu = "Paused Mods"

// Keep each search result attached to the scanned file as the watcher runs.
type pausedModRef struct {
	label, detail, path, digest, id string
}

func (w *workspace) browsePausedMods() {
	w.menuAt(pausedModsMenu)
	w.mods.pausedRefs = nil
	for _, e := range w.mods.entries {
		if label, detail, ok := pausedModRow(e); ok {
			w.mods.pausedRefs = append(w.mods.pausedRefs, pausedModRef{label, detail, e.Path, e.Digest, e.ID})
		}
	}
}

func (w *workspace) pausedOptions() []option {
	refs := w.mods.pausedRefs
	rows := make([]option, 0, len(refs))
	for i := range refs {
		ref := &refs[i]
		rows = append(rows, option{ref.label, ref.detail, func() {
			if w.menu != pausedModsMenu || i >= len(w.mods.pausedRefs) || ref != &w.mods.pausedRefs[i] {
				return
			}
			idx := w.mods.catalogIndex()
			if j, ok := idx.byPath[ref.path]; ok && !idx.duplicatePaths[ref.path] {
				e := w.mods.entries[j]
				label, detail, paused := pausedModRow(e)
				if paused && e.Path == ref.path && e.Digest == ref.digest && e.ID == ref.id && label == ref.label && detail == ref.detail {
					w.mods.path = ref.path
					w.menuAt(modDetailMenu)
					return
				}
			}
			w.notice = "Mod changed · Reopen Paused Mods"
		}})
	}
	return rows
}
