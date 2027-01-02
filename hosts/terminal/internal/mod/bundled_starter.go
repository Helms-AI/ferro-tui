package mod

import (
	"cmp"
	"errors"
	"strings"
)

// StarterRequest identifies a bundled template by schema and ID or full title.
// An empty Title keeps the template's original display title.
type StarterRequest struct {
	SchemaVersion int
	Template      string
	Title         string
}

// BundledDraft builds an editable local preview without resolving saved Mods.
func BundledDraft(req StarterRequest) (Manifest, error) {
	switch req.SchemaVersion {
	case formVersion:
		for _, s := range starterDesigns {
			if req.Template == s.ID || strings.EqualFold(req.Template, s.Title) {
				m, err := StarterDraft(s.Title, cmp.Or(req.Title, s.Title))
				if err != nil {
					return Manifest{}, err
				}
				if err := Validate(m); err != nil {
					return Manifest{}, err
				}
				return m, nil
			}
		}
	case dashboardVersion:
		templates, err := embeddedDashboards()
		if err != nil {
			return Manifest{}, err
		}
		for _, m := range templates {
			if id, ok := dashboardStarterIDs[m.Title]; ok && (req.Template == id || strings.EqualFold(req.Template, m.Title)) {
				return copyPreview(m).WithTitle(cmp.Or(req.Title, m.Title))
			}
		}
	}
	return Manifest{}, errors.New("Choose a bundled template for this schema")
}
