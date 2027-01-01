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

	// Compose before renaming so the first tab retains its template label.
	base := templates[0]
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
		named, err := m.WithTitle(req.Title)
		if err != nil {
			return Draft{}, err
		}
		if err := history.Push(named); err != nil {
			return Draft{}, err
		}
	}
	return history, nil
}
