package mod_test

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMetricCatalog(t *testing.T) {
	wanted := []mod.MetricDescriptor{
		{"workspace.files", "Ferro files", "Ferro files"},
		{"tools.ready", "Tools", "Tools"},
		{"run.check", "Check", "Last check"},
		{"run.test", "Tests", "Last test"},
		{"run.build", "Build", "Last build"},
		{"git.branch", "Branch", "Git branch"},
		{"agents.running", "Agent requests", "Running agents"},
		{"git.operation", "Operation", "Git operation"},
		{"mods.ready", "Ready Mods", "Ready Mods"},
		{"mods.paused", "Paused Mods", "Paused Mods"},
		{"mods.disabled", "Disabled Mods", "Disabled Mods"},
		{"agents.activity", "Agent activity", "Agent activity"},
	}
	bindings := mod.DashboardCapabilities().Bindings
	if len(bindings) != len(wanted) {
		t.Fatal(bindings)
	}
	for i, want := range wanted {
		got, ok := mod.LookupMetric(mod.MetricID(bindings[i]))
		if !ok || got != want {
			t.Fatalf("binding %s got %#v", bindings[i], got)
		}
		got.Title = "changed"
		again, _ := mod.LookupMetric(want.ID)
		if again != want {
			t.Fatal("caller changed catalog")
		}
	}
	if _, ok := mod.LookupMetric("run.unknown"); ok {
		t.Fatal("unknown binding")
	}
}
