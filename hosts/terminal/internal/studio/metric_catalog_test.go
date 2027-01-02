package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMetricByDisplayedLabel(t *testing.T) {
	for _, id := range mod.DashboardCapabilities().Bindings {
		metric, _ := mod.LookupMetric(mod.MetricID(id))
		if panelBinding(id).title() != metric.Title {
			t.Fatal(id)
		}
		for _, title := range []string{metric.Title, metric.Discovery} {
			if got, ok := requestedDashboardMetric("Add the " + title + " metric"); !ok || got != id {
				t.Errorf("label %s → %s, want %s", title, got, id)
			}
		}
	}
	for _, text := range []string{"Add the Build metric and run tests", "Run the Build metric", "Add the unknown metric", "Add tests"} {
		if _, ok := requestedDashboardMetric(text); ok {
			t.Error(text)
		}
	}
}
