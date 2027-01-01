package mod

import (
	"errors"
	"slices"
)

// AddTaskStatusLinks adds missing status links beside the task list in one edit.
func (d *Draft) AddTaskStatusLinks() error {
	m, pos, err := d.destinationPreview(DestinationProjectTasks)
	if err != nil {
		return err
	}
	table, err := m.dashboardTasks(false)
	if err != nil && !errors.Is(err, ErrNoTaskTable) {
		return err
	}
	switch {
	case pos.siblings != nil:
		pos.index++
	case table != nil:
		pos, _ = m.findComponent(func(c *Component) bool { return c == table })
	default:
		pos = componentPosition{siblings: &m.View, index: len(m.View)}
	}
	existing := make(map[DestinationID]bool)
	for id := range m.NavigationLinks() {
		existing[id] = true
	}
	var links []Component
	for _, dest := range dashboardDestinations {
		if dest.scope != "" && !existing[dest.ID] {
			links = append(links, Component{Kind: dashboardNavigate, Value: string(dest.ID)})
		}
	}
	if len(links) == 0 {
		return errors.New("All task status links are already on this dashboard")
	}
	*pos.siblings = slices.Insert(*pos.siblings, pos.index, links...)
	return d.Push(*m)
}
