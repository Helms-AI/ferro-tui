package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Freeze only picker metadata so a rescan cannot redirect a highlighted row.
type libraryRef struct {
	name, id, path, digest string
}

func (w *workspace) dashboardSnapshot() []libraryRef {
	return w.dashboardChoices(0)
}

func (w *workspace) dashboardChoices(limit int) []libraryRef {
	ids := w.mods.catalogIndex().byID
	provider := w.provider().ID
	version := mod.DashboardCapabilities().SchemaVersion
	var refs []libraryRef
	for _, e := range w.mods.entries {
		if e.SchemaVersion == version && canRevise(e) && len(ids[e.ID]) == 1 && e.Supports(provider) {
			refs = append(refs, libraryRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest})
			if len(refs) == limit {
				break
			}
		}
	}
	return refs
}

func (w *workspace) dashboardOptions() []option {
	return w.libraryOptions(dashboardLibrary, func(ref libraryRef) {
		e, err := w.verifiedDashboardSource(ref.id)
		if err != nil || !ref.matches(e) {
			w.notice = "Dashboard changed · reopen the library"
			return
		}
		w.mods.path = e.Path
		w.menuAt(modDetailMenu)
	})
}

func (ref libraryRef) matches(e *mod.Entry) bool {
	return e != nil && e.ID == ref.id && e.Path == ref.path && e.Digest == ref.digest
}

func (w *workspace) libraryOptions(menu string, choose func(libraryRef)) []option {
	rows := make([]option, 0, len(w.mods.library))
	for i := range w.mods.library {
		ref := &w.mods.library[i]
		rows = append(rows, option{ref.name, ref.id, func() {
			if w.menu != menu || i >= len(w.mods.library) || &w.mods.library[i] != ref {
				return
			}
			choose(*ref)
		}})
	}
	return rows
}
