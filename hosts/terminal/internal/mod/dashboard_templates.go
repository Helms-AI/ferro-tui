package mod

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"sync"
)

//go:embed dashboard_templates.json
var dashboardTemplateSource string

// Templates describe only the view. The host derives the command list and
// assigns preview identity through the same validation used for Chat designs.
type dashboardTemplate struct {
	Title string      `json:"title"`
	View  []Component `json:"view"`
}

type dashboardTemplateSet []dashboardTemplate

const templatePackVersion = 1

type dashboardTemplatePack struct {
	PackVersion     int                  `json:"pack_version"`
	DashboardSchema int                  `json:"dashboard_schema"`
	Templates       dashboardTemplateSet `json:"templates"`
}

var errTemplatePackVersion = fmt.Errorf("Expected pack_version %d and dashboard_schema %d", templatePackVersion, dashboardVersion)

// Only the embedded source is immutable. Local files still decode on each
// load. Keep the shared manifests private and copy before exposing any view.
var embeddedDashboards = sync.OnceValues(func() ([]Manifest, error) {
	return decodeDashboardTemplates([]byte(dashboardTemplateSource))
})

// DashboardTemplates returns independent, unregistered previews in menu order.
func DashboardTemplates() ([]Manifest, error) {
	templates, err := embeddedDashboards()
	if err != nil {
		return nil, err
	}
	out := make([]Manifest, len(templates))
	for i, m := range templates {
		out[i] = copyPreview(m)
	}
	return out, nil
}

func decodeDashboardTemplates(raw []byte) ([]Manifest, error) {
	if len(raw) > sourceLimit {
		return nil, errors.New("dashboard templates exceed 16 KiB")
	}
	var templates dashboardTemplateSet
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		var pack dashboardTemplatePack
		if err := decode(raw, &pack); err != nil {
			return nil, err
		}
		if pack.PackVersion != templatePackVersion || pack.DashboardSchema != dashboardVersion {
			return nil, errTemplatePackVersion
		}
		templates = pack.Templates
	} else if err := decode(raw, &templates); err != nil {
		return nil, err
	}
	if len(templates) == 0 {
		return nil, errors.New("no dashboard templates available")
	}
	seen := make(map[string]bool, len(templates))
	previews := make([]Manifest, 0, len(templates))
	for i, t := range templates {
		m, err := Dashboard(t.Title, t.View)
		if err != nil {
			return nil, fmt.Errorf("dashboard template %d · %w", i+1, err)
		}
		key := dashboardTitleKey(m.Title)
		if seen[key] {
			return nil, errors.New("dashboard template titles must be unique")
		}
		seen[key] = true
		previews = append(previews, m)
	}
	return previews, nil
}

func dashboardTitleKey(title string) string {
	return strings.ToLower(strings.TrimSpace(title))
}
