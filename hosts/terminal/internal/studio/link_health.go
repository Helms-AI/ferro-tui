package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Report each affected dashboard once, using only the current catalog scan.
func (w *workspace) dashboardsNeedingRepair() []libraryRef {
	sources := w.dashboardSnapshot()
	affected := sources[:0]
	version := mod.DashboardCapabilities().SchemaVersion
	for _, source := range sources {
		e := w.bindingEntry(source.id, source.path, version)
		if e == nil {
			continue
		}
		for _, value := range mod.DashboardDestinations(e.Manifest) {
			link, ok := linkedDestination(mod.DestinationID(value))
			if !ok {
				continue
			}
			if target, _ := w.resolveLink(link); target == nil {
				affected = append(affected, source)
				break
			}
		}
	}
	clear(sources[len(affected):])
	return affected
}
