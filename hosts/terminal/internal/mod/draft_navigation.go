package mod

import (
	"errors"
	"slices"
)

func (d *Draft) destinationPreview(id DestinationID) (*Manifest, componentPosition, error) {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return nil, componentPosition{}, errors.New("Open a dashboard preview first")
	}
	if _, ok := DestinationLabel(id); !ok {
		return nil, componentPosition{}, errors.New("Unknown dashboard destination")
	}
	pos, multiple := m.findComponent(func(n *Component) bool {
		return n.Kind == dashboardNavigate && n.Value == string(id)
	})
	if multiple {
		return nil, componentPosition{}, errors.New("Multiple matching links · choose a unique destination")
	}
	return &m, pos, nil
}

// AddDashboardDestination appends a host menu link as one undoable edit.
func (d *Draft) AddDashboardDestination(id DestinationID) error {
	m, pos, err := d.destinationPreview(id)
	if err != nil {
		return err
	}
	if pos.siblings != nil {
		return errors.New("Destination already on dashboard")
	}
	m.View = append(m.View, Component{Kind: dashboardNavigate, Value: string(id)})
	return d.Push(*m)
}

// RemoveDashboardDestination preserves all sibling components and tab groups.
func (d *Draft) RemoveDashboardDestination(id DestinationID) error {
	m, pos, err := d.destinationPreview(id)
	if err != nil {
		return err
	}
	if pos.siblings == nil {
		return errors.New("Destination missing from dashboard")
	}
	if len(*pos.siblings) == 1 {
		return errors.New("Only item here · add another item first")
	}
	*pos.siblings = slices.Delete(*pos.siblings, pos.index, pos.index+1)
	return d.Push(*m)
}
