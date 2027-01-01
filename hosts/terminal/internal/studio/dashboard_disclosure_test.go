package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardContentLabel(t *testing.T) {
	note := mod.Component{Kind: "text", Value: "Private note"}
	list := mod.Component{Kind: "list", Rows: [][]string{{"Private item"}}}
	table := mod.Component{Kind: "table", Columns: []string{"Private heading"}, Rows: [][]string{{"Private cell"}}}
	for _, tc := range []struct {
		items []mod.Component
		want  string
	}{
		{nil, "Includes layout and labels"},
		{[]mod.Component{note}, "Includes text"},
		{[]mod.Component{list}, "Includes lists"},
		{[]mod.Component{table}, "Includes table data"},
		{[]mod.Component{list, note}, "Includes text and lists"},
		{[]mod.Component{table, note}, "Includes text and table data"},
		{[]mod.Component{table, list}, "Includes lists and table data"},
		{[]mod.Component{table, list, note, list}, "Includes text, lists and table data"},
	} {
		hidden := append([]mod.Component{{Kind: "navigate", Value: "workflow:private"}}, tc.items...)
		view := []mod.Component{{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "Private label", Children: []mod.Component{{Kind: "metric", Binding: "git.branch"}}},
			{Kind: "group", Label: "Other", Children: []mod.Component{{Kind: "group", Children: hidden}}},
		}}}
		if got := dashboardContentLabel(view); got != tc.want || len(got) > 36 {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
