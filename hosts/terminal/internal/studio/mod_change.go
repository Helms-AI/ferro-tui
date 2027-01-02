package studio

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type designTurn struct{ request, result string }

type designCounts struct {
	metrics                     map[mod.MetricID]int
	totals                      map[string]int
	adjacent, sideBySide, pairs int
}

func countDesign(m mod.Manifest) designCounts {
	counts := designCounts{metrics: make(map[mod.MetricID]int), totals: map[string]int{"field": len(m.Fields)}}
	counts.visit(m.View, false)
	return counts
}

func (counts *designCounts) visit(nodes []mod.Component, horizontal bool) {
	if horizontal && len(nodes) == 2 && nodes[0].Kind == "metric" && nodes[1].Kind == "metric" {
		counts.pairs++
	}
	for i, c := range nodes {
		counts.totals[c.Kind]++
		if c.Kind == "button" {
			counts.totals["action:"+c.Action]++
		}
		if c.Kind == "navigate" {
			counts.totals["link:"+c.Value]++
		}
		if c.Kind == "metric" {
			counts.metrics[mod.MetricID(c.Binding)]++
		}
		// A single metric next to a button does not form a metric row.
		if c.Kind == "metric" && (i > 0 && nodes[i-1].Kind == "metric" || i+1 < len(nodes) && nodes[i+1].Kind == "metric") {
			counts.adjacent++
			if horizontal {
				counts.sideBySide++
			}
		}
		counts.visit(c.Children, c.Kind == "group" && c.Value == "horizontal")
	}
}

func metricChange(old, next designCounts) string {
	if old.totals["metric"] == 0 || old.totals["metric"] != next.totals["metric"] {
		return ""
	}
	var from, to string
	for _, binding := range mod.DashboardCapabilities().Bindings {
		id := mod.MetricID(binding)
		metric, _ := mod.LookupMetric(id)
		switch old.metrics[id] - next.metrics[id] {
		case 0:
			continue
		case 1:
			if from != "" {
				return "Metrics changed"
			}
			from = metric.Discovery
		case -1:
			if to != "" {
				return "Metrics changed"
			}
			to = metric.Discovery
		default:
			return "Metrics changed"
		}
	}
	if from == "" || to == "" {
		return ""
	}
	return from + " → " + to
}

// Defaults belong to the local registration, outside the portable design.
func sameFieldDesign(a, b mod.Field) bool {
	return a.ID == b.ID && a.Kind == b.Kind && a.Label == b.Label && slices.Equal(a.Options, b.Options)
}

// Derive receipts from the validated design, without consulting live data.
func designSummary(before, after mod.Manifest) string {
	if before.SchemaVersion == 0 {
		return "Preview updated"
	}
	old, next := countDesign(before), countDesign(after)
	var parts []string
	if change := metricChange(old, next); change != "" {
		parts = append(parts, change)
	}
	if old.totals["metric"] == next.totals["metric"] && old.adjacent == next.adjacent && old.sideBySide != next.sideBySide {
		switch next.sideBySide {
		case 0:
			parts = append(parts, "Metric layout · stacked")
		case next.adjacent:
			parts = append(parts, "Metric layout · side by side")
		default:
			parts = append(parts, fmt.Sprintf("Side-by-side metrics %d → %d", old.sideBySide, next.sideBySide))
		}
	}
	if len(parts) == 0 && old.totals["metric"] == next.totals["metric"] && old.pairs != next.pairs {
		parts = append(parts, fmt.Sprintf("Metric pairs %d → %d", old.pairs, next.pairs))
	}
	for _, item := range []struct{ kind, label string }{
		{"field", "Fields"}, {"metric", "Metrics"}, {"table", "Tables"}, {"list", "Lists"}, {"tabs", "Tab bars"}, {"text", "Text blocks"}, {"group", "Groups"},
	} {
		k, name := item.kind, item.label
		if old.totals[k] == next.totals[k] {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %d → %d", name, old.totals[k], next.totals[k]))
	}
	if old.totals["button"]+next.totals["button"] > 0 {
		for _, action := range mod.DashboardCapabilities().Actions {
			key := "action:" + action
			if old.totals[key] != next.totals[key] {
				label, _ := mod.DashboardActionLabel(mod.DashboardActionID(action))
				parts = append(parts, fmt.Sprintf("%s button %d → %d", label, old.totals[key], next.totals[key]))
			}
		}
	}
	if old.totals["metrics"]+next.totals["metrics"] > 0 {
		from, to := slices.Collect(before.MetricReferences()), slices.Collect(after.MetricReferences())
		if !slices.Equal(from, to) {
			if len(from) == 0 {
				from = []string{"none"}
			}
			if len(to) == 0 {
				to = []string{"none"}
			}
			parts = append(parts, "Shared metrics · "+strings.Join(from, ", ")+" → "+strings.Join(to, ", "))
		}
	}
	if old.totals["navigate"]+next.totals["navigate"] > 0 {
		for _, id := range mod.DashboardDestinations(before, after) {
			key := "link:" + id
			if old.totals[key] != next.totals[key] {
				label, _ := mod.DestinationLabel(mod.DestinationID(id))
				parts = append(parts, fmt.Sprintf("%s link %d → %d", label, old.totals[key], next.totals[key]))
			}
		}
	}
	if before.SchemaVersion == mod.FormCapabilities().SchemaVersion && after.SchemaVersion == before.SchemaVersion && len(before.Fields) == len(after.Fields) {
		if before.Template != after.Template {
			parts = append(parts, "Template changed")
		}
		if !slices.EqualFunc(before.Fields, after.Fields, sameFieldDesign) {
			parts = append(parts, "Fields changed")
		}
		if len(before.Commands) == 1 && len(after.Commands) == 1 && before.Commands[0].Label != after.Commands[0].Label {
			parts = append(parts, "Button changed")
		}
	}
	if before.ReviewQuestion != after.ReviewQuestion {
		label := "Review question changed"
		if before.ReviewQuestion == "" {
			label = "Review question added"
		} else if after.ReviewQuestion == "" {
			label = "Review question removed"
		}
		parts = append(parts, label)
	}
	if before.Title != after.Title {
		parts = append(parts, "Title changed")
	}
	if len(parts) == 0 {
		return "Preview updated"
	}
	return strings.Join(parts, " · ")
}
