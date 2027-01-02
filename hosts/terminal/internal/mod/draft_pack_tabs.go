package mod

import "errors"

// AddPackTabs appends the remaining templates in pack order as one revision.
// The original title identifies the chosen template even after a draft rename.
func (d *Draft) AddPackTabs(sections DashboardSections, originalTitle string) error {
	original, ok := sections.byTitle[dashboardTitleKey(originalTitle)]
	if !ok {
		return errors.New("Original dashboard missing from pack")
	}
	if len(sections.titles) < 2 {
		return errors.New("No other templates in this pack")
	}
	current, ok := d.Current()
	if !ok || current.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}

	// Stage each normal tab edit separately so a late conflict preserves redo.
	var staged Draft
	if err := staged.Push(current); err != nil {
		return err
	}
	for i, title := range sections.titles {
		if title == original.Title {
			continue
		}
		if err := staged.AddPackTab(sections, title); err != nil {
			return &TabSourceError{Index: i, Err: err}
		}
	}
	next, _ := staged.Current()
	return d.Push(next)
}
