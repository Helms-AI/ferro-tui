package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestOutlineRemovalRoundTrip(t *testing.T) {
	caps := mod.DashboardCapabilities()
	var components []mod.Component
	for _, id := range caps.Actions {
		components = append(components, mod.Component{Kind: "button", Action: id})
	}
	for _, id := range caps.Bindings {
		components = append(components, mod.Component{Kind: "metric", Binding: id})
	}
	for _, id := range append(caps.Destinations, "workflow:release-check", "dashboard:metrics_2") {
		components = append(components, mod.Component{Kind: "navigate", Value: id})
	}
	for _, id := range []string{"pulse", "before-review", strings.Repeat("x", 48)} {
		components = append(components, mod.Component{Kind: "metrics", Value: "dashboard:" + id})
	}
	for _, c := range components {
		t.Run(c.Kind+"/"+c.Value+c.Action+c.Binding, func(t *testing.T) {
			keep := mod.Component{Kind: "text", Value: "Do not remove"}
			m, err := mod.Dashboard("Review", []mod.Component{keep, c})
			if err != nil {
				t.Fatal(err)
			}
			items, err := mod.DashboardItems(m)
			if err != nil {
				t.Fatal(err)
			}
			item := items[1]
			item.Label, item.Detail = "private label", "private detail"
			text := outlineRemoval(item)
			if !strings.HasPrefix(text, "Remove ") || strings.Contains(text, "private") {
				t.Fatal("expected local instruction from host metadata", text)
			}
			var w workspace
			b := &w.mods.builder
			if err := b.history.Push(m); err != nil {
				t.Fatal(err)
			}
			b.preview.update(m)
			if matched, err := w.localDashboardEdit(text); !matched || err != nil {
				t.Fatal("instruction did not round-trip", text, err)
			}
			if got, ok := b.history.Current(); !ok || len(got.View) != 1 || got.View[0].Kind != keep.Kind || got.View[0].Value != keep.Value {
				t.Fatal("removed wrong component")
			}
		})
	}
}

func TestOutlineRemovalUnsupported(t *testing.T) {
	for _, item := range []mod.DashboardItem{
		{Kind: "text", Action: "test"}, {Kind: "group", Binding: "run.test"}, {Kind: "table", Destination: "runs.menu"},
		{Kind: "button", Action: "exec"}, {Kind: "metric", Binding: "private"}, {Kind: "navigate", Destination: "dashboard:private/file"},
		{Kind: "metrics", Destination: "workflow:private"}, {Kind: "metrics", Destination: "runs.menu"}, {Kind: "metrics", Destination: "dashboard:Private"},
	} {
		if got := outlineRemoval(item); got != "" {
			t.Errorf("unsupported instruction %q", got)
		}
	}
}
