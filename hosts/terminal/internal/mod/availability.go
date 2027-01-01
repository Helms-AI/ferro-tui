package mod

import "slices"

// AvailabilityState describes a host route at the most recent scan.
type AvailabilityState string

const (
	AvailabilityReady        AvailabilityState = "ready"
	AvailabilityDisabled     AvailabilityState = "disabled"
	AvailabilityBroken       AvailabilityState = "broken"
	AvailabilityUnbound      AvailabilityState = "unbound"
	AvailabilityBindingError AvailabilityState = "binding_error"
)

// Availability separates provider readiness from the version-specific Chat grant.
type Availability struct {
	State       AvailabilityState `json:"state"`
	ChatEnabled bool              `json:"chat_enabled"`
}

// Availability reports snapshot metadata only. Call CanShare before advertising a Mod.
func (e Entry) Availability(providerID string) Availability {
	state := AvailabilityUnbound
	switch {
	case e.Disabled:
		state = AvailabilityDisabled
	case e.Problem != "" || e.ID == "":
		state = AvailabilityBroken
	case e.Supports(providerID):
		state = AvailabilityReady
	case slices.ContainsFunc(e.Bindings, func(b Binding) bool { return b.Provider == providerID && b.Problem != "" }):
		state = AvailabilityBindingError
	}
	return Availability{State: state, ChatEnabled: e.ChatEnabled}
}
