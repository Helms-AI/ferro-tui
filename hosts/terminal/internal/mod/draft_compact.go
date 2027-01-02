package mod

import (
	"errors"
	"slices"
)

// CompactDashboardMetrics pairs adjacent metrics within their existing
// sections. The renderer stacks each pair when the pane is narrow.
func (d *Draft) CompactDashboardMetrics() error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	root := Component{Children: m.View}
	if !compactMetrics(&root) {
		return errors.New("No metrics to compact · Place two metrics together")
	}
	m.View = root.Children
	return d.Push(m)
}

func compactMetrics(parent *Component) bool {
	children := parent.Children
	if parent.Kind == dashboardGroup {
		pure := !slices.ContainsFunc(children, func(c Component) bool { return c.Kind != dashboardMetric })
		if parent.Value == "horizontal" {
			if !pure || len(children) <= 2 {
				return false
			}
			parent.Value = "vertical"
		} else if pure && len(children) == 2 {
			// Keep the existing heading or tab, without adding another level.
			parent.Value = "horizontal"
			return true
		}
	}
	changed := false
	for i := 0; i < len(children); i++ {
		child := &children[i]
		if child.Kind == dashboardMetric && i+1 < len(children) && children[i+1].Kind == dashboardMetric {
			pair := Component{Kind: dashboardGroup, Value: "horizontal", Children: slices.Clone(children[i : i+2])}
			children = slices.Replace(children, i, i+2, pair)
			changed = true
		} else if len(child.Children) > 0 && compactMetrics(child) {
			changed = true
		}
	}
	parent.Children = children
	return changed
}
