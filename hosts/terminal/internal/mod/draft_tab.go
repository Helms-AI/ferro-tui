package mod

// AddDashboardTab copies a bundled dashboard into a new tab.
func (d *Draft) AddDashboardTab(title string) error {
	return d.addBundledSection(title, true)
}

// AddSavedTab copies a saved dashboard's view without its registration.
func (d *Draft) AddSavedTab(source Manifest) error {
	return d.addSavedSection(source, true)
}

// AddPackTab uses the selected pack snapshot without reopening a file.
func (d *Draft) AddPackTab(sections DashboardSections, title string) error {
	return d.addPackSection(sections, title, true)
}

func appendDashboardTab(current Manifest, section Component) []Component {
	if len(current.View) == 1 && current.View[0].Kind == dashboardTabs {
		tabs := &current.View[0]
		tabs.Children = append(tabs.Children, section)
		return current.View
	}
	original := Component{Kind: dashboardGroup, Label: current.Title, Children: current.View}
	return []Component{{Kind: dashboardTabs, Children: []Component{original, section}}}
}

// Section edits target a group by name across all tabs, including inactive ones.
func duplicateGroupNames(view []Component) bool {
	names := make(map[string]bool)
	return hasDashboardComponent(view, func(c Component) bool {
		if c.Kind != dashboardGroup || c.Label == "" {
			return false
		}
		name := dashboardTitleKey(c.Label)
		if names[name] {
			return true
		}
		names[name] = true
		return false
	})
}
