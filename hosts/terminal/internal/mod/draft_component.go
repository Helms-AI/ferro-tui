package mod

type componentPosition struct {
	siblings *[]Component
	index    int
}

// Search a validated draft copy, retaining the owning slice for nested edits.
// The second result reports ambiguity as soon as a second match is found.
func (m *Manifest) findComponent(matches func(*Component) bool) (componentPosition, bool) {
	var pos componentPosition
	var multiple func(*[]Component) bool
	multiple = func(nodes *[]Component) bool {
		for i := range *nodes {
			n := &(*nodes)[i]
			if matches(n) {
				if pos.siblings != nil {
					return true
				}
				pos = componentPosition{siblings: nodes, index: i}
			}
			if multiple(&n.Children) {
				return true
			}
		}
		return false
	}
	if multiple(&m.View) {
		return componentPosition{}, true
	}
	return pos, false
}

// Keep a sole tab strip at the root of a validated dashboard.
func (m *Manifest) appendDashboardContent(items ...Component) {
	view := &m.View
	if len(m.View) == 1 && m.View[0].Kind == dashboardTabs {
		view = &m.View[0].Children[0].Children
	}
	*view = append(*view, items...)
}
