package mod_test

import (
	"errors"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTabSourceError(t *testing.T) {
	a := tabDraft(t, "Links", mod.Component{Kind: "navigate", Value: "agents.ask"})
	b := tabDraft(t, "Notes", mod.Component{Kind: "text", Value: "Plan"})
	repeated := tabDraft(t, "Other", a.View...)
	duplicate := tabDraft(t, " LINKS ", b.View...)
	saved := b
	saved.ID, saved.Name = "notes", "Notes"
	invalid := b
	invalid.Commands = nil
	cyclic := b
	cyclic.View = []mod.Component{{Kind: "group"}}
	cyclic.View[0].Children = cyclic.View
	tabbed, err := mod.DashboardComponentExample("tabs")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		templates []mod.Manifest
		index     int
		message   string
	}{
		{"invalid", []mod.Manifest{a, invalid}, 1, "Choose a valid dashboard pack"},
		{"cycle", []mod.Manifest{cyclic, a}, 0, "Choose a valid dashboard pack"},
		{"wrong schema", []mod.Manifest{a, b, draftForm("Workflow")}, 2, "Choose a valid dashboard pack"},
		{"registered", []mod.Manifest{a, saved}, 1, "Choose unregistered dashboard previews"},
		{"existing tabs", []mod.Manifest{tabbed, a}, 0, "Choose dashboards without existing tabs"},
		{"duplicate title", []mod.Manifest{a, b, duplicate}, 2, "Dashboard titles must be unique"},
		{"late conflict", []mod.Manifest{a, b, repeated}, 2, "Duplicate link to Ask agents · keep only one"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draft, err := mod.ComposeDashboardTabs(mod.DashboardTabsRequest{Title: "Desk", Templates: tc.templates})
			var problem *mod.TabSourceError
			if !errors.As(err, &problem) || problem.Index != tc.index {
				t.Fatalf("wanted source %d, got %v", tc.index, err)
			}
			if problem.Err == nil || problem.Err.Error() != tc.message || err.Error() != tc.message || errors.Unwrap(problem) != problem.Err || !errors.Is(err, problem.Err) {
				t.Fatal("lost original error", err)
			}
			if draft.Revision() != 0 {
				t.Fatal("partial composition")
			}
		})
	}
	for _, req := range []mod.DashboardTabsRequest{{Title: "Desk", Templates: []mod.Manifest{a}}, {Templates: []mod.Manifest{a, b}}} {
		_, err := mod.ComposeDashboardTabs(req)
		var problem *mod.TabSourceError
		if err == nil || errors.As(err, &problem) {
			t.Fatal("request error should not identify a source", err)
		}
	}
}
