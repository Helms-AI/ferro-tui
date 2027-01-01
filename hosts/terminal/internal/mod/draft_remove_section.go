package mod

import (
	"errors"
	"slices"
)

// RemoveDashboardSection drops a unique named group as one undoable edit.
func (d *Draft) RemoveDashboardSection(title string) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	key := dashboardTitleKey(title)
	if key == "" {
		return errors.New("Choose a named section")
	}
	pos, multiple := m.findComponent(func(n *Component) bool {
		return n.Kind == dashboardGroup && dashboardTitleKey(n.Label) == key
	})
	if multiple {
		return errors.New("Multiple matching sections · choose a unique name")
	}
	if pos.siblings == nil {
		return errors.New("Section missing from dashboard")
	}
	if len(*pos.siblings) == 1 {
		return errors.New("Only item here · add another item first")
	}
	*pos.siblings = slices.Delete(*pos.siblings, pos.index, pos.index+1)

	// Keep actions still used elsewhere and restore render-only mode if none remain.
	next, err := Dashboard(m.Title, m.View)
	if err != nil {
		return err
	}
	return d.Push(next)
}
