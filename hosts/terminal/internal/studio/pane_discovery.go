package studio

import (
	"strconv"
	"strings"
)

// Count each compatible entry once per catalog and provider. Pane slots
// share schema versions, so changing the selection needs no new scan.
func (w *workspace) paneAvailability(slot paneContribution) string {
	const empty = "No matches · F9 to add"
	index := w.mods.catalogIndex()
	if index.count == 0 {
		return empty
	}
	provider := w.provider().ID
	if index.paneCounts == nil || index.paneProvider != provider {
		index.paneProvider = provider
		index.paneCounts = make(map[int]int)
		for i := range w.mods.entries {
			e := &w.mods.entries[i]
			if w.bindingEntry(e.ID, e.Path, e.SchemaVersion) != nil {
				index.paneCounts[e.SchemaVersion]++
			}
		}
	}
	var parts []string
	add := func(version int, kind string) {
		count := index.paneCounts[version]
		if count == 0 || !slot.Accepts(version) {
			return
		}
		if count != 1 {
			kind += "s"
		}
		parts = append(parts, strconv.Itoa(count)+" "+kind)
	}
	add(slot.DashboardSchema, "dashboard")
	add(slot.FormSchema, "form")
	if len(parts) == 0 {
		return empty
	}
	return strings.Join(parts, " · ")
}
