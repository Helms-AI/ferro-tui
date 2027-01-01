package mod

import (
	"cmp"
	"errors"
	"slices"
)

// ArrangeDashboardMetrics reflows each run of neighboring metrics as one
// undoable change. Horizontal groups still stack in narrow panes.
func (d *Draft) ArrangeDashboardMetrics(sideBySide bool) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	layout := metricArrangement{direction: "vertical"}
	if sideBySide {
		layout.direction = "horizontal"
	}
	// The root flows vertically and has no group direction of its own.
	root := Component{Children: m.View}
	layout.arrange(&root)
	switch {
	case !layout.paired:
		return errors.New("Place two metrics together first")
	case !layout.changed && sideBySide:
		return errors.New("Metrics already side by side")
	case !layout.changed:
		return errors.New("Metrics already stacked")
	}
	m.View = root.Children
	return d.Push(m)
}

type metricArrangement struct {
	direction       string
	paired, changed bool
}

func (a *metricArrangement) arrange(parent *Component) {
	for i := 0; i < len(parent.Children); {
		child := &parent.Children[i]
		if child.Kind != dashboardMetric {
			if len(child.Children) > 0 {
				a.arrange(child)
			}
			i++
			continue
		}
		start := i
		for i < len(parent.Children) && parent.Children[i].Kind == dashboardMetric {
			i++
		}
		if i-start < 2 {
			continue
		}
		a.paired = true
		if cmp.Or(parent.Value, "vertical") == a.direction {
			continue
		}
		a.changed = true
		// Change a pure group's direction in place, preserving its heading,
		// tab shortcut and position. Mixed layouts keep all other siblings.
		if parent.Kind == dashboardGroup && i-start == len(parent.Children) {
			parent.Value = a.direction
			return
		}
		group := Component{Kind: dashboardGroup, Value: a.direction, Children: slices.Clone(parent.Children[start:i])}
		parent.Children = slices.Replace(parent.Children, start, i, group)
		i = start + 1
	}
}
