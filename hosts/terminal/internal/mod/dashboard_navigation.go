package mod

// DestinationID identifies a host-owned menu. Dashboards cannot supply its label or handler.
type DestinationID string

const (
	DestinationPausedMods      DestinationID = "mods.paused"
	DestinationSavedDashboards DestinationID = "dashboards.saved"
	DestinationAgents          DestinationID = "agents.menu"
	DestinationSavedWorkflows  DestinationID = "workflows.saved"
)

type dashboardDestination struct {
	ID    DestinationID
	Label string
}

var dashboardDestinations = [...]dashboardDestination{
	{DestinationPausedMods, "Paused Mods"},
	{DestinationSavedDashboards, "Saved dashboards"},
	{DestinationAgents, "Agents"},
	{DestinationSavedWorkflows, "Saved workflows"},
}

// DestinationLabel looks up the host label of a supported menu link.
func DestinationLabel(id DestinationID) (string, bool) {
	for _, dest := range dashboardDestinations {
		if dest.ID == id {
			return dest.Label, true
		}
	}
	return "", false
}
