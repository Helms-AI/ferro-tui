package mod

import (
	"errors"
	"slices"
)

// DashboardSections holds independent designs for the current editing session.
type DashboardSections struct {
	byTitle map[string]dashboardTemplate
	titles  []string
}

// NewDashboardSections snapshots a validated pack without retaining its path,
// registration details or generated commands.
func NewDashboardSections(templates []Manifest) (DashboardSections, error) {
	if len(templates) == 0 {
		return DashboardSections{}, errors.New("Choose a nonempty dashboard pack")
	}
	sections := DashboardSections{
		byTitle: make(map[string]dashboardTemplate, len(templates)),
		titles:  make([]string, 0, len(templates)),
	}
	for i, m := range templates {
		if m.SchemaVersion != dashboardVersion || Validate(m) != nil {
			return DashboardSections{}, &TabSourceError{Index: i, Err: errors.New("Choose a valid dashboard pack")}
		}
		key := dashboardTitleKey(m.Title)
		if _, ok := sections.byTitle[key]; ok {
			return DashboardSections{}, &TabSourceError{Index: i, Err: errors.New("Dashboard titles must be unique")}
		}
		sections.titles = append(sections.titles, m.Title)
		sections.byTitle[key] = dashboardTemplate{Title: m.Title, View: cloneComponents(m.View)}
	}
	return sections, nil
}

// Titles returns a copy of the dashboard titles in pack order.
func (sections DashboardSections) Titles() []string {
	return slices.Clone(sections.titles)
}

// AddPackSection derives actions from the selected view and applies the same
// composition rules as adding a saved dashboard.
func (d *Draft) AddPackSection(sections DashboardSections, title string) error {
	return d.addPackSection(sections, title, false)
}

func (d *Draft) addPackSection(sections DashboardSections, title string, asTab bool) error {
	design, ok := sections.byTitle[dashboardTitleKey(title)]
	if !ok {
		return errors.New("Unknown dashboard section")
	}
	source, err := Dashboard(design.Title, design.View)
	if err != nil {
		return err
	}
	return d.addSavedSection(source, asTab)
}
