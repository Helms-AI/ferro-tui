package mod

import "errors"

// RenameDashboardTab changes one top-level tab heading without moving its content.
func (d *Draft) RenameDashboardTab(title, next string) error {
	m, i, err := d.dashboardTab(title)
	if err != nil {
		return err
	}
	if !label(next) {
		return errors.New("Use a tab name of 1–80 bytes")
	}
	tab := &m.View[0].Children[i]
	if tab.Label == next {
		return errors.New("The tab already has this name")
	}
	tab.Label = next
	if duplicateGroupNames(m.View) {
		return errors.New("Choose distinct names for tabs and sections")
	}
	return d.Push(m)
}
