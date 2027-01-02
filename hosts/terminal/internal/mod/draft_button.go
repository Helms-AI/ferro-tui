package mod

import (
	"errors"
	"slices"
)

// AddDashboardButton appends one built-in action to the preview.
func (d *Draft) AddDashboardButton(id DashboardActionID) error {
	return d.editDashboardButton(id, false)
}

// RemoveDashboardButton removes one unambiguous action without dropping a group.
func (d *Draft) RemoveDashboardButton(id DashboardActionID) error {
	return d.editDashboardButton(id, true)
}

func (d *Draft) editDashboardButton(id DashboardActionID, remove bool) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	if _, ok := DashboardActionLabel(id); !ok {
		return errors.New("Unknown dashboard action")
	}
	pos, multiple := m.findComponent(func(n *Component) bool {
		return n.Kind == dashboardButton && n.Action == string(id)
	})
	switch {
	case multiple:
		return errors.New("Multiple matching buttons · choose a unique action")
	case remove && pos.siblings == nil:
		return errors.New("Button missing from dashboard")
	case remove && len(*pos.siblings) == 1:
		return errors.New("Only item here · add another item first")
	case remove:
		*pos.siblings = slices.Delete(*pos.siblings, pos.index, pos.index+1)
	case pos.siblings != nil:
		return errors.New("Button already on dashboard")
	default:
		m.View = append(m.View, Component{Kind: dashboardButton, Action: string(id)})
	}
	// Always rederive commands from the complete view, including the render
	// fallback when the final button has been removed.
	next, err := Dashboard(m.Title, m.View)
	if err != nil {
		return err
	}
	return d.Push(next)
}
