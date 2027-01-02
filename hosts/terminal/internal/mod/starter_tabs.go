package mod

import "errors"

// StarterTabsRequest names a dashboard and its ordered bundled templates.
type StarterTabsRequest struct {
	Title     string
	Templates []string
}

// StarterTabs composes bundled dashboards as one undoable edit.
func StarterTabs(req StarterTabsRequest) (Draft, error) {
	if len(req.Templates) < 2 || len(req.Templates) > 4 {
		return Draft{}, errors.New("Choose 2 to 4 dashboard templates")
	}
	templates := make([]Manifest, len(req.Templates))
	for i, name := range req.Templates {
		m, err := BundledDraft(StarterRequest{SchemaVersion: dashboardVersion, Template: name})
		if err != nil {
			return Draft{}, err
		}
		templates[i] = m
	}
	sections, err := NewDashboardSections(templates)
	if err != nil {
		return Draft{}, err
	}
	return composeNamedTabs(req.Title, templates[0], sections)
}

// DashboardTabsRequest names a dashboard and its ordered preview designs.
type DashboardTabsRequest struct {
	Title     string
	Templates []Manifest
}

// ComposeDashboardTabs gives each validated preview exactly one tab and
// records the combined dashboard as one edit of the renamed first design.
func ComposeDashboardTabs(req DashboardTabsRequest) (Draft, error) {
	templates := req.Templates
	if len(templates) < 2 || len(templates) > 4 {
		return Draft{}, errors.New("Choose 2 to 4 dashboard templates")
	}
	sections, err := NewDashboardSections(templates)
	if err != nil {
		return Draft{}, err
	}
	for i, m := range templates {
		if m.ID != "preview" || m.Name != "Preview" || m.Menu != "Mods" || m.OpenKey != "" || m.Before != "" || m.After != "" {
			return Draft{}, &TabSourceError{Index: i, Err: errors.New("Choose unregistered dashboard previews")}
		}
		if hasDashboardComponent(m.View, func(c Component) bool { return c.Kind == dashboardTabs }) {
			return Draft{}, &TabSourceError{Index: i, Err: errors.New("Choose dashboards without existing tabs")}
		}
	}
	return composeNamedTabs(req.Title, templates[0], sections)
}

func composeNamedTabs(title string, base Manifest, sections DashboardSections) (Draft, error) {
	// Compose before renaming so the first tab retains its template label.
	var staged Draft
	if err := staged.Push(base); err != nil {
		return Draft{}, err
	}
	if err := staged.AddPackTabs(sections, base.Title); err != nil {
		return Draft{}, err
	}
	combined, _ := staged.Current()

	var history Draft
	for _, m := range []Manifest{base, combined} {
		named, err := m.WithTitle(title)
		if err != nil {
			return Draft{}, err
		}
		if err := history.Push(named); err != nil {
			return Draft{}, err
		}
	}
	return history, nil
}
