package mod

// DestinationID identifies a host-owned menu. Dashboards cannot supply its label or handler.
type DestinationID string

const (
	DestinationPausedMods      DestinationID = "mods.paused"
	DestinationSavedDashboards DestinationID = "dashboards.saved"
)

func DestinationLabel(id DestinationID) (string, bool) {
	switch id {
	case DestinationPausedMods:
		return "Paused Mods", true
	case DestinationSavedDashboards:
		return "Saved dashboards", true
	default:
		return "", false
	}
}
