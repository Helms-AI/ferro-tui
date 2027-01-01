package mod

import "errors"

// SetDashboardTabShortcut assigns a letter to a named top-level tab.
// An empty key clears the shortcut.
func (d *Draft) SetDashboardTabShortcut(title, key string) error {
	m, index, err := d.dashboardTab(title)
	if err != nil {
		return err
	}
	tab := &m.View[0].Children[index]
	if tab.Shortcut == key {
		return errors.New("Tab shortcut is already set that way")
	}
	tab.Shortcut = key
	// Push checks the letter and its uniqueness across all nested tab bars.
	return d.Push(m)
}
