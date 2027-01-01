package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Freeze only picker metadata so a rescan cannot redirect a highlighted row.
type dashboardRef struct {
	name, id, path, digest string
}

func (w *workspace) dashboardSnapshot() []dashboardRef {
	ids := w.mods.catalogIndex().byID
	provider := w.provider().ID
	version := mod.DashboardCapabilities().SchemaVersion
	var refs []dashboardRef
	for _, e := range w.mods.entries {
		if e.SchemaVersion == version && canRevise(e) && len(ids[e.ID]) == 1 && e.Supports(provider) {
			refs = append(refs, dashboardRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest})
		}
	}
	return refs
}

func (w *workspace) dashboardOptions() []option {
	rows := make([]option, 0, len(w.mods.library))
	for i := range w.mods.library {
		ref := &w.mods.library[i]
		rows = append(rows, option{ref.name, ref.id, func() {
			if w.menu != dashboardLibrary || i >= len(w.mods.library) || &w.mods.library[i] != ref {
				return
			}
			e, err := w.verifiedDashboardSource(ref.id)
			if err != nil || e.ID != ref.id || e.Path != ref.path || e.Digest != ref.digest {
				w.notice = "Dashboard changed · reopen the library"
				return
			}
			w.mods.path = e.Path
			w.menuAt(modDetailMenu)
		}})
	}
	return rows
}
