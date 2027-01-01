package mod

import "errors"

// WithTitle updates the preview title and an exact generated brief heading.
// Registration identity, field IDs and custom templates stay unchanged.
func (m Manifest) WithTitle(title string) (Manifest, error) {
	if !label(title) {
		return Manifest{}, errors.New("Use a title of 1–80 bytes")
	}
	generated := m.SchemaVersion == formVersion && len(m.Fields) > 0 && m.Template == m.generatedFieldTemplate()
	m.Title = title
	if generated {
		if slot.MatchString(title) {
			return Manifest{}, errors.New("Use a title without field placeholders")
		}
		m.Template = m.generatedFieldTemplate()
	}
	return m, nil
}

func (d *Draft) Rename(title string) error {
	m, ok := d.Current()
	if !ok {
		return errors.New("Open a Mod preview first")
	}
	if title == m.Title {
		return errors.New("The preview already has this title")
	}
	next, err := m.WithTitle(title)
	if err != nil {
		return err
	}
	return d.Push(next)
}
