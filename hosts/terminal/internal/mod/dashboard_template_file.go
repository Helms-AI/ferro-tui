package mod

import "errors"

// LoadDashboardTemplates reads a versioned pack or legacy array into unregistered
// previews. Keep paths, labels and raw decoder diagnostics out of the UI.
func LoadDashboardTemplates(path string) ([]Manifest, error) {
	raw, err := readSourceFile(path)
	if err != nil {
		return nil, errors.New("Choose a readable template file up to 16 KiB")
	}
	previews, err := decodeDashboardTemplates(raw)
	if err != nil {
		if errors.Is(err, errTemplatePackVersion) {
			return nil, errTemplatePackVersion
		}
		var problem *DashboardCompatibilityError
		if errors.As(err, &problem) {
			return nil, problem
		}
		return nil, errors.New("Expected a template pack or JSON array with unique titles and valid views")
	}
	return previews, nil
}
