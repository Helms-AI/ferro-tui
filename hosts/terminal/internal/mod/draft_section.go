package mod

import (
	"errors"
	"slices"
)

// AddDashboardSection copies a bundled template into the preview as one
// named group. No template reference or registration survives the edit.
func (d *Draft) AddDashboardSection(title string) error {
	return d.addBundledSection(title, false)
}

func (d *Draft) addBundledSection(title string, asTab bool) error {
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
	return d.appendSection(current, templates[i].Title, templates[i].View, asTab)
}

// AddSavedSection validates a saved dashboard, then copies only the title
// and view. The resulting draft has no link to the source registration.
func (d *Draft) AddSavedSection(source Manifest) error {
	return d.addSavedSection(source, false)
}

func (d *Draft) addSavedSection(source Manifest, asTab bool) error {
	current, ok := d.Current()
	if !ok || current.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	if source.SchemaVersion != dashboardVersion || Validate(source) != nil {
		return errors.New("Choose a valid saved dashboard")
	}
	return d.appendSection(current, source.Title, source.View, asTab)
}

func (d *Draft) appendSection(current Manifest, title string, view []Component, asTab bool) error {
	key := dashboardTitleKey(title)
	if dashboardTitleKey(current.Title) == key {
		return errors.New("Cannot add a dashboard to itself")
	}
	if hasDashboardComponent(current.View, func(c Component) bool {
		return c.Kind == dashboardGroup && dashboardTitleKey(c.Label) == key
	}) {
		return errors.New("Section already on dashboard")
	}
	if err := checkSectionLinks(current.View, view); err != nil {
		return err
	}
	section := Component{Kind: dashboardGroup, Label: title, Children: view}
	if asTab {
		current.View = appendDashboardTab(current, section)
		if duplicateGroupNames(current.View) {
			return errors.New("Choose distinct names for tabs and sections")
		}
	} else {
		current.View = append(current.View, section)
	}
	// Derive the combined command list from validated buttons only.
	next, err := Dashboard(current.Title, current.View)
	if err != nil {
		return err
	}
	return d.Push(next)
}

// Existing dashboards may repeat links. Only reject repetitions introduced
// by the new section, so its links can be edited by destination afterward.
func checkSectionLinks(current, incoming []Component) error {
	section := Manifest{View: incoming}
	for _, value := range DashboardDestinations(section) {
		found, multiple := section.findComponent(func(n *Component) bool {
			return n.Kind == dashboardNavigate && n.Value == value
		})
		if !multiple && found.siblings == nil {
			continue
		}
		if multiple || hasDashboardComponent(current, func(n Component) bool {
			return n.Kind == dashboardNavigate && n.Value == value
		}) {
			label, _ := DestinationLabel(DestinationID(value))
			return errors.New("Duplicate link to " + label + " · keep only one")
		}
	}
	return nil
}
