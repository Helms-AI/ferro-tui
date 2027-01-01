package mod

// ReferencedMods lists distinct local targets in first-use order, including
// shared metrics and inactive tabs. It never resolves or follows a reference.
func (m Manifest) ReferencedMods() []DestinationID {
	var refs []DestinationID
	seen := make(map[DestinationID]bool)
	hasDashboardComponent(m.View, func(node Component) bool {
		if node.Kind != dashboardNavigate && node.Kind != dashboardMetricsRef {
			return false
		}
		id := DestinationID(node.Value)
		if seen[id] {
			return false
		}
		if _, ok := DashboardTarget(id); !ok {
			if _, workflow := WorkflowTarget(id); node.Kind != dashboardNavigate || !workflow {
				return false
			}
		}
		seen[id] = true
		refs = append(refs, id)
		return false
	})
	return refs
}
