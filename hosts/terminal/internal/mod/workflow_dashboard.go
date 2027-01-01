package mod

import (
	"errors"
	"fmt"
)

// WorkflowDashboard builds a local preview containing only ordered workflow
// references. The host resolves each target when the link is opened.
func WorkflowDashboard(ids []string) (Manifest, error) {
	if len(ids) == 0 || len(ids) > dashboardSize {
		return Manifest{}, fmt.Errorf("Choose 1 to %d workflows", dashboardSize)
	}
	seen := make(map[string]bool, len(ids))
	view := make([]Component, len(ids))
	for i, id := range ids {
		if !validID.MatchString(id) || seen[id] {
			return Manifest{}, errors.New("Choose distinct, valid workflow IDs")
		}
		seen[id] = true
		view[i] = Component{Kind: dashboardNavigate, Value: "workflow:" + id}
	}
	return Dashboard("Workflow dashboard", view)
}
