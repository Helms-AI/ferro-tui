package studio

import (
	"fmt"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"strings"
)

type designTurn struct{ request, result string }

// Derive receipts from the validated design, without consulting live data.
func designSummary(before, after mod.Manifest) string {
	if before.SchemaVersion == 0 {
		return "Preview updated"
	}
	count := func(m mod.Manifest) map[string]int {
		totals := map[string]int{"field": len(m.Fields)}
		var visit func([]mod.Component)
		visit = func(nodes []mod.Component) {
			for _, c := range nodes {
				totals[c.Kind]++
				visit(c.Children)
			}
		}
		visit(m.View)
		return totals
	}
	old, next := count(before), count(after)
	var parts []string
	for _, item := range []struct{ kind, label string }{
		{"field", "Fields"}, {"metric", "Metrics"}, {"button", "Buttons"}, {"table", "Tables"}, {"list", "Lists"}, {"tabs", "Tab bars"}, {"text", "Text blocks"}, {"group", "Groups"},
	} {
		k, name := item.kind, item.label
		if old[k] == next[k] {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %d → %d", name, old[k], next[k]))
	}
	if before.Title != after.Title {
		parts = append(parts, "Title changed")
	}
	if len(parts) == 0 {
		return "Preview updated"
	}
	return strings.Join(parts, " · ")
}
