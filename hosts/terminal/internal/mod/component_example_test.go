package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardComponentExample(t *testing.T) {
	for _, kind := range mod.DashboardCapabilities().Components {
		t.Run(kind, func(t *testing.T) {
			m, err := mod.DashboardComponentExample(kind)
			if err != nil || len(m.View) != 1 || m.View[0].Kind != kind {
				t.Fatal("missing standalone example", err)
			}
			var draft mod.Draft
			if err := draft.Push(m); err != nil {
				t.Fatal(err)
			}
			action := "render"
			if kind == "button" {
				action = "test"
			}
			if len(m.Commands) != 1 || m.Commands[0].Action != action {
				t.Fatal("unexpected command")
			}
			n := m.View[0]
			switch kind {
			case "group":
				if n.Value != "horizontal" || len(n.Children) != 2 || n.Children[0].Binding != "run.build" || n.Children[1].Binding != "run.test" {
					t.Fatal("expected build and test metrics")
				}
			case "tabs":
				if len(n.Children) != 2 || n.Children[0].Shortcut != "g" || n.Children[1].Shortcut != "c" || !mod.HasDashboardMetric(n.Children[0].Children, "git.branch") || !mod.HasDashboardMetric(n.Children[1].Children, "run.check") {
					t.Fatal("expected keyboard-accessible Git and Checks tabs")
				}
			case "metrics":
				if n.Value != "dashboard:project-pulse" {
					t.Fatal("expected a dashboard metric reference")
				}
			case "metric":
				if n.Binding != "git.branch" {
					t.Fatal("expected current branch binding")
				}
			case "list":
				if len(n.Rows) < 2 || !strings.Contains(n.Rows[0][0], "diff") {
					t.Fatal("expected review checklist")
				}
			case "table":
				if !reflect.DeepEqual(n.Columns, []string{"Case", "Verify"}) || len(n.Rows) < 2 {
					t.Fatal("expected instructional test plan")
				}
			case "navigate":
				if n.Value != "runs.menu" {
					t.Fatal("expected Runs link")
				}
			case "text":
				if !strings.Contains(n.Value, "review") {
					t.Fatal("expected review reminder")
				}
			case "button":
				if n.Action != "test" {
					t.Fatal("expected test action")
				}
			default:
				t.Fatal("missing contract example assertions")
			}
			if len(n.Rows) > 0 {
				n.Rows[0][0] = "changed"
			}
			if len(n.Children) > 0 {
				n.Children[0].Label = "changed"
			}
			m.Commands[0].Action = "changed"
			original, _ := draft.Current()
			again, err := mod.DashboardComponentExample(kind)
			if err != nil || !reflect.DeepEqual(again, original) {
				t.Fatal("shared mutable example", err)
			}
		})
	}
}

func TestDashboardComponentExampleUnknown(t *testing.T) {
	for _, kind := range []string{"", "Group", "group ", "private\x1b", "exec", "workflow:private", "run.test"} {
		got, err := mod.DashboardComponentExample(kind)
		if err == nil || strings.Contains(err.Error(), "private") || !reflect.DeepEqual(got, mod.Manifest{}) {
			t.Fatal("expected safe rejection", err)
		}
	}
}
