package studio

import (
	"fmt"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type designTurn struct{ request, result string }

type designCounts struct {
	totals               map[string]int
	adjacent, sideBySide int
}

func countDesign(m mod.Manifest) designCounts {
	counts := designCounts{totals: map[string]int{"field": len(m.Fields)}}
	counts.visit(m.View, false)
	return counts
}

func (counts *designCounts) visit(nodes []mod.Component, horizontal bool) {
	for i, c := range nodes {
		counts.totals[c.Kind]++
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

// Derive receipts from the validated design, without consulting live data.
func designSummary(before, after mod.Manifest) string {
	if before.SchemaVersion == 0 {
		return "Preview updated"
	}
	old, next := countDesign(before), countDesign(after)
	var parts []string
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
	for _, item := range []struct{ kind, label string }{
		{"field", "Fields"}, {"metric", "Metrics"}, {"button", "Buttons"}, {"table", "Tables"}, {"list", "Lists"}, {"tabs", "Tab bars"}, {"text", "Text blocks"}, {"group", "Groups"},
	} {
		k, name := item.kind, item.label
		if old.totals[k] == next.totals[k] {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %d → %d", name, old.totals[k], next.totals[k]))
	}
	if before.Title != after.Title {
		parts = append(parts, "Title changed")
	}
	if len(parts) == 0 {
		return "Preview updated"
	}
	return strings.Join(parts, " · ")
}
