package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardExamples(t *testing.T) {
	c := mod.DashboardCapabilities()
	titles := make(map[string]bool)
	check := func(m mod.Manifest, err error, want mod.Component, label, action string) {
		t.Helper()
		if err != nil || m.SchemaVersion != c.SchemaVersion || m.ID != "preview" || mod.Validate(m) != nil || !reflect.DeepEqual(m.View, []mod.Component{want}) {
			t.Errorf("missing valid preview for %+v: %v", want, err)
			return
		}
		if !strings.Contains(m.Title, label) || titles[m.Title] {
			t.Errorf("missing distinct title for %q: %q", label, m.Title)
		}
		titles[m.Title] = true
		if len(m.Commands) != 1 || m.Commands[0].Action != action {
			t.Errorf("wrong commands for %q: %v", label, m.Commands)
		}
	}
	for _, binding := range c.Bindings {
		id := mod.MetricID(binding)
		metric, _ := mod.LookupMetric(id)
		m, err := mod.DashboardMetricExample(id)
		check(m, err, mod.Component{Kind: "metric", Binding: binding}, metric.Discovery, "render")
	}
	for _, action := range c.Actions {
		id := mod.DashboardActionID(action)
		label, _ := mod.DashboardActionLabel(id)
		m, err := mod.DashboardActionExample(id)
		check(m, err, mod.Component{Kind: "button", Action: action}, label, action)
	}
	for _, destination := range c.Destinations {
		id := mod.DestinationID(destination)
		label, _ := mod.DestinationLabel(id)
		m, err := mod.DashboardLinkExample(id)
		check(m, err, mod.Component{Kind: "navigate", Value: destination}, label, "render")
	}
}

func TestDashboardExamplesRejectUnadvertised(t *testing.T) {
	reject := func(m mod.Manifest, err error) {
		t.Helper()
		if err == nil || !reflect.DeepEqual(m, mod.Manifest{}) || strings.Contains(err.Error(), "private") {
			t.Error("expected rejection without echoing private input")
		}
	}
	for _, id := range []string{"", "private", "workflow:private"} {
		reject(mod.DashboardMetricExample(mod.MetricID(id)))
		reject(mod.DashboardActionExample(mod.DashboardActionID(id)))
		reject(mod.DashboardLinkExample(mod.DestinationID(id)))
	}
	reject(mod.DashboardMetricExample("test"))
	reject(mod.DashboardActionExample("run.test"))
	reject(mod.DashboardLinkExample("git.branch"))
}
