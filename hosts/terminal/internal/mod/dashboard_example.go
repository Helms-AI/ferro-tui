package mod

import (
	"errors"
	"slices"
)

// DashboardMetricExample previews one catalog metric without reading its value.
func DashboardMetricExample(id MetricID) (Manifest, error) {
	metric, ok := LookupMetric(id)
	if !ok {
		return Manifest{}, errors.New("Choose a dashboard metric")
	}
	return Dashboard(metric.Discovery+" metric", []Component{{Kind: dashboardMetric, Binding: string(id)}})
}

// DashboardActionExample builds a button preview without running its action.
func DashboardActionExample(id DashboardActionID) (Manifest, error) {
	label, ok := DashboardActionLabel(id)
	if !ok || !slices.Contains(DashboardCapabilities().Actions, string(id)) {
		return Manifest{}, errors.New("Choose a dashboard action")
	}
	return Dashboard(label+" button", []Component{{Kind: dashboardButton, Action: string(id)}})
}

// DashboardLinkExample only offers static menus, never a user's workflow IDs.
func DashboardLinkExample(id DestinationID) (Manifest, error) {
	for _, dest := range dashboardDestinations {
		if dest.ID == id {
			return Dashboard(dest.Label+" link", []Component{{Kind: dashboardNavigate, Value: string(id)}})
		}
	}
	return Manifest{}, errors.New("Choose a dashboard link")
}
