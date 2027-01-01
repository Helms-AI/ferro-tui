package mod

import "errors"

// Rename changes only the preview title, preserving registration identity and field IDs.
func (d *Draft) Rename(title string) error {
	m, ok := d.Current()
	if !ok {
		return errors.New("Open a Mod preview first")
	}
	if !label(title) {
		return errors.New("Use a title of 1–80 bytes")
	}
	if title == m.Title {
		return errors.New("The preview already has this title")
	}
	m.Title = title
	return d.Push(m)
}
