package mod

import (
	"errors"
	"reflect"
)

// PreviousDashboard reconstructs a preview from this session's preceding
// dashboard design. Registration, placement and grants stay with the catalog.
func (e Entry) PreviousDashboard() (Manifest, error) {
	if !e.CanRestore || e.CLI || e.Disabled || e.Problem != "" || e.SchemaVersion != dashboardVersion {
		return Manifest{}, errors.New("No previous dashboard available")
	}
	// A file may return to the same digest with a different predecessor.
	current, _, err := e.checkedRoute("offline", false)
	if err != nil || !current.CanRestore || current.restore != e.restore || current.ID != e.ID || current.SchemaVersion != dashboardVersion {
		return Manifest{}, errors.New("Dashboard changed · reopen")
	}
	prior, err := parseManifest(current.restore)
	if err != nil || prior.SchemaVersion != dashboardVersion || prior.ID != current.ID {
		return Manifest{}, errors.New("Previous version is not the same dashboard")
	}
	if prior.Title == current.Title && reflect.DeepEqual(prior.View, current.View) {
		return Manifest{}, errors.New("Dashboard design unchanged")
	}
	return Dashboard(prior.Title, prior.View)
}
