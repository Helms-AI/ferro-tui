package mod_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardCompatibility(t *testing.T) {
	c := mod.DashboardCapabilities()
	unsafe := "\x1b[2Jprivate_data\n\u202e" + strings.Repeat("x", 8192)
	ready := mod.Component{Kind: "text", Value: "Ready"}
	tests := []struct {
		name          string
		node          mod.Component
		field, reason string
		choices       []string
	}{
		{"unknown kind", mod.Component{Kind: unsafe, Value: unsafe}, "kind", "component", c.Components},
		{"unknown binding", mod.Component{Kind: "metric", Binding: unsafe}, "binding", "metric", c.Bindings},
		{"unknown action", mod.Component{Kind: "button", Action: unsafe}, "action", "action", c.Actions},
		{"missing action", mod.Component{Kind: "button"}, "action", "action", c.Actions},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			group := mod.Component{Kind: "group", Label: "Private", Children: []mod.Component{ready, ready, tt.node}}
			view := []mod.Component{ready, {Kind: "tabs", Children: []mod.Component{group}}}
			expected := "view[1].children[0].children[2]." + tt.field + " · unknown dashboard " + tt.reason + " · choose " + strings.Join(tt.choices, ", ")
			if tt.field == "binding" {
				expected = "view[1][0][2].binding unknown metric " + strings.Join(tt.choices, " ")
			}
			m, previewErr := mod.Dashboard("Private", view)
			if m.View != nil || m.Commands != nil {
				t.Fatal("unreviewable preview escaped validation")
			}
			valid, err := mod.Dashboard("Installed", []mod.Component{ready})
			if err != nil {
				t.Fatal(err)
			}
			valid.View = view
			for _, err := range []error{previewErr, mod.Validate(valid)} {
				var problem *mod.DashboardCompatibilityError
				if !errors.As(err, &problem) || problem.Error() != expected {
					t.Fatalf("compatibility diagnostic = %v, want %q", err, expected)
				}
			}
		})
	}
}

func TestDashboardCompatibilityBounds(t *testing.T) {
	c := mod.DashboardCapabilities()
	view := []mod.Component{{Kind: "metric", Binding: "private"}}
	for i := 1; i < c.MaxDepth; i++ {
		view = []mod.Component{{Kind: "group", Children: view}}
	}
	_, err := mod.Dashboard("Preview", view)
	prefix := "view[0]" + strings.Repeat("[0]", c.MaxDepth-1) + ".binding"
	var problem *mod.DashboardCompatibilityError
	if !errors.As(err, &problem) || !strings.HasPrefix(problem.Error(), prefix) || len(problem.Error()) > 192 {
		t.Fatalf("unexpected bounded diagnostic: %v", err)
	}
	_, err = mod.Dashboard("Preview", []mod.Component{{Kind: "group", Children: view}})
	if err == nil || errors.As(err, &problem) {
		t.Fatalf("overdeep input should remain a structure error: %v", err)
	}
}

func TestDashboardTabCompatibility(t *testing.T) {
	_, err := mod.Dashboard("Preview", []mod.Component{{Kind: "tabs", Children: []mod.Component{{Kind: "hidden"}}}})
	var problem *mod.DashboardCompatibilityError
	if !errors.As(err, &problem) || !strings.HasPrefix(problem.Error(), "view[0].children[0].kind") || !strings.Contains(problem.Error(), "named group") || strings.Contains(problem.Error(), "hidden") {
		t.Fatalf("expected tab-specific guidance, got %v", err)
	}
}

func TestDashboardCompatibilityDeepMetricChoices(t *testing.T) {
	c := mod.DashboardCapabilities()
	bad := mod.Component{Kind: "metric", Binding: "private"}
	for i := 1; i < c.MaxDepth; i++ {
		nodes := make([]mod.Component, 10, 11)
		for j := range nodes {
			nodes[j] = mod.Component{Kind: "text", Value: "row"}
		}
		bad = mod.Component{Kind: "group", Children: append(nodes, bad)}
	}
	_, err := mod.Dashboard("Preview", []mod.Component{bad})
	prefix := "view[0]" + strings.Repeat("[10]", c.MaxDepth-1) + ".binding"
	var problem *mod.DashboardCompatibilityError
	if !errors.As(err, &problem) || len(problem.Error()) > 192 || problem.Error() != prefix+" choose "+strings.Join(c.Bindings, " ") {
		t.Fatalf("expected bounded guidance with complete path and metrics: %v", err)
	}
}

func TestDashboardCompatibilityShallowMetricChoices(t *testing.T) {
	bad := mod.Component{Kind: "metric", Binding: "private"}
	_, err := mod.Dashboard("Preview", []mod.Component{{Kind: "group", Children: []mod.Component{bad}}})
	want := "view[0].children[0].binding unknown metric " + strings.Join(mod.DashboardCapabilities().Bindings, " ")
	var problem *mod.DashboardCompatibilityError
	if !errors.As(err, &problem) || len(problem.Error()) > 192 || problem.Error() != want {
		t.Fatalf("expected full child path and complete choices: %v", err)
	}
}

func TestDeepDestinationHelp(t *testing.T) {
	c := mod.DashboardCapabilities()
	view := []mod.Component{{Kind: "navigate", Value: "private"}}
	for i := 1; i < c.MaxDepth; i++ {
		view = []mod.Component{{Kind: "group", Children: view}}
	}
	_, err := mod.Dashboard("Preview", view)
	prefix := "view[0]" + strings.Repeat(".children[0]", c.MaxDepth-1) + ".value"
	var problem *mod.DashboardCompatibilityError
	if !errors.As(err, &problem) || !strings.HasPrefix(err.Error(), prefix) || !strings.Contains(err.Error(), "ferro-tui mod capabilities") || strings.Contains(err.Error(), "private") || len(err.Error()) > 192 {
		t.Fatal("expected bounded help and full path", err)
	}
}
