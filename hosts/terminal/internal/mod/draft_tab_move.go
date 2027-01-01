package mod

import (
	"errors"
	"slices"
)

// TabPosition describes an absolute or single-step move in a dashboard tab bar.
type TabPosition string

const (
	TabFirst TabPosition = "first"
	TabLast  TabPosition = "last"
	TabLeft  TabPosition = "left"
	TabRight TabPosition = "right"
)

func (d *Draft) dashboardTab(title string) (Manifest, int, error) {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion || len(m.View) != 1 || m.View[0].Kind != dashboardTabs {
		return Manifest{}, -1, errors.New("Open a dashboard with a single top-level tab bar")
	}
	tabs := m.View[0].Children
	key := dashboardTitleKey(title)
	from := -1
	for i, tab := range tabs {
		if dashboardTitleKey(tab.Label) != key {
			continue
		}
		if from >= 0 {
			return Manifest{}, -1, errors.New("Multiple matching tabs · choose a unique name")
		}
		from = i
	}
	if from < 0 {
		return Manifest{}, -1, errors.New("Choose an existing tab")
	}
	return m, from, nil
}

// MoveDashboardTab moves an entire named tab, including its shortcut and content.
func (d *Draft) MoveDashboardTab(title string, position TabPosition) error {
	m, from, err := d.dashboardTab(title)
	if err != nil {
		return err
	}
	tabs := m.View[0].Children
	var to int
	switch position {
	case TabFirst:
		to = 0
	case TabLast:
		to = len(tabs) - 1
	case TabLeft:
		to = from - 1
	case TabRight:
		to = from + 1
	default:
		return errors.New("Choose first, last, left or right")
	}
	if from == to || to < 0 || to >= len(tabs) {
		return errors.New("Tab already at this edge")
	}
	selected := tabs[from]
	m.View[0].Children = slices.Insert(slices.Delete(tabs, from, from+1), to, selected)
	// The order of first appearances determines the command list.
	next, err := Dashboard(m.Title, m.View)
	if err != nil {
		return err
	}
	return d.Push(next)
}
