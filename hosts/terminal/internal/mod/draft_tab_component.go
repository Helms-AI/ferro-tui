package mod

import "errors"

// AddToDashboardTab appends one metric, shared metric reference, button or link to a named top-level tab.
func (d *Draft) AddToDashboardTab(title string, component Component) error {
	m, index, err := d.dashboardTab(title)
	if err != nil {
		return err
	}
	target := &m.View[0].Children[index]
	switch component.Kind {
	case dashboardMetric:
		if HasDashboardMetric(m.View, component.Binding) {
			return errors.New("Metric already on dashboard")
		}
	case dashboardMetricsRef:
		if hasDashboardComponent(m.View, func(n Component) bool { return n.Kind == dashboardMetricsRef && n.Value == component.Value }) {
			return errors.New("Metrics from this dashboard already included")
		}
	case dashboardButton:
		if hasDashboardComponent(m.View, func(n Component) bool { return n.Kind == dashboardButton && n.Action == component.Action }) {
			return errors.New("Button already on dashboard")
		}
	case dashboardNavigate:
		if hasDashboardComponent(m.View, func(n Component) bool { return n.Kind == dashboardNavigate && n.Value == component.Value }) {
			return errors.New("Destination already on dashboard")
		}
	default:
		return errors.New("Choose a metric, shared metrics, button or link")
	}
	target.Children = append(target.Children, component)
	// Validate the complete layout and derive commands in tab order.
	next, err := Dashboard(m.Title, m.View)
	if err != nil {
		return err
	}
	return d.Push(next)
}
