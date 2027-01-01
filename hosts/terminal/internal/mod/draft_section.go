package mod

import (
	"errors"
	"slices"
)

// AddDashboardSection copies a bundled template into the preview as one
// named group. No template reference or registration survives the edit.
func (d *Draft) AddDashboardSection(title string) error {
	current, ok := d.Current()
	if !ok || current.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	templates, err := DashboardTemplates()
	if err != nil {
		return err
	}
	// Use the same key that rejects ambiguous titles when loading the bundle.
	key := dashboardTitleKey(title)
	i := slices.IndexFunc(templates, func(m Manifest) bool { return dashboardTitleKey(m.Title) == key })
	if i < 0 {
		return errors.New("Unknown dashboard template")
	}
	if dashboardTitleKey(current.Title) == key {
		return errors.New("Cannot add a dashboard to itself")
	}
	if hasDashboardComponent(current.View, func(c Component) bool {
		return c.Kind == dashboardGroup && dashboardTitleKey(c.Label) == key
	}) {
		return errors.New("Section already on dashboard")
	}
	section := Component{Kind: dashboardGroup, Label: templates[i].Title, Children: templates[i].View}
	// Derive the combined command list from validated buttons only.
	next, err := Dashboard(current.Title, append(current.View, section))
	if err != nil {
		return err
	}
	return d.Push(next)
}
