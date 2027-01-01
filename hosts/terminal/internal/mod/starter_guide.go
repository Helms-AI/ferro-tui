package mod

import (
	"errors"
	"strings"
)

// StarterGuideCatalog lists examples for the bundled dashboard and workflow templates.
type StarterGuideCatalog struct {
	Version  int              `json:"version"`
	Starters []StarterExample `json:"starters"`
}

// StarterExample pairs a local Chat request with its stable template identity.
type StarterExample struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Kind          string `json:"kind"`
	Prompt        string `json:"prompt"`
	SchemaVersion int    `json:"schema_version"`
}

// StarterGuide returns a fresh snapshot in dashboard then workflow order.
func StarterGuide() (StarterGuideCatalog, error) {
	dashboards, err := DashboardStarters()
	if err != nil {
		return StarterGuideCatalog{}, err
	}
	return starterGuideFrom(dashboards, WorkflowStarters())
}

func starterGuideFrom(dashboards DashboardStarterCatalog, workflows StarterCatalog) (StarterGuideCatalog, error) {
	rows := make([]StarterExample, 0, len(dashboards.Starters)+len(workflows.Starters))
	for _, d := range dashboards.Starters {
		rows = append(rows, StarterExample{ID: d.ID, Title: d.Title, Kind: "Dashboard", SchemaVersion: dashboards.DashboardSchema})
	}
	for _, f := range workflows.Starters {
		rows = append(rows, StarterExample{ID: f.ID, Title: f.Title, Kind: "Workflow", SchemaVersion: workflows.FormSchema})
	}
	seen := make(map[string]bool, len(rows))
	for i, example := range rows {
		if !validID.MatchString(example.ID) || seen[example.ID] {
			return StarterGuideCatalog{}, errors.New("Bundled starter IDs must be valid and unique")
		}
		seen[example.ID] = true
		rows[i].Prompt = "Create a " + strings.ToLower(example.Kind) + " called My " + example.Title + " using template " + example.ID
	}
	return StarterGuideCatalog{Version: 1, Starters: rows}, nil
}
