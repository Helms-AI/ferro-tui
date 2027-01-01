package mod

// ReferencedMods lists distinct local targets in first-use order, including
// shared metrics and inactive tabs. It never resolves or follows a reference.
func (m Manifest) ReferencedMods() []DestinationID {
	return DashboardReferences(m)
}

// DashboardReferences collects local IDs across designs, preserving the
// first occurrence in template and layout order without resolving targets.
func DashboardReferences(templates ...Manifest) []DestinationID {
	var refs []DestinationID
	seen := make(map[DestinationID]bool)
	for _, m := range templates {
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
	}
	return refs
}

// ReferencesMod stops at the first direct reference, including inactive tabs.
// Shared metrics accept dashboard IDs only.
func (m Manifest) ReferencesMod(target DestinationID) bool {
	return NewReferenceQuery(target).Matches(m)
}

// ReferenceQuery validates a typed destination once for a whole catalog scan.
type ReferenceQuery struct {
	target    DestinationID
	dashboard bool
}

func NewReferenceQuery(target DestinationID) ReferenceQuery {
	_, dashboard := DashboardTarget(target)
	if !dashboard {
		if _, workflow := WorkflowTarget(target); !workflow {
			return ReferenceQuery{}
		}
	}
	return ReferenceQuery{target: target, dashboard: dashboard}
}

// Matches never resolves a target or reads a source file.
func (q ReferenceQuery) Matches(m Manifest) bool {
	return q.target != "" && hasDashboardComponent(m.View, func(node Component) bool {
		return DestinationID(node.Value) == q.target && (node.Kind == dashboardNavigate || q.dashboard && node.Kind == dashboardMetricsRef)
	})
}
