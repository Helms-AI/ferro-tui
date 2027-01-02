package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMetricRemovalByCatalog(t *testing.T) {
	for _, binding := range mod.DashboardCapabilities().Bindings {
		metric, _ := mod.LookupMetric(mod.MetricID(binding))
		for _, text := range []string{
			"Remove the " + metric.Title + " metric",
			"Remove " + metric.Discovery + " metric",
			"Remove " + binding,
			"Please remove the " + strings.ToUpper(metric.Discovery) + " metric.",
		} {
			id, matched, err := requestedMetricRemoval(text)
			if err != nil || !matched || id != metric.ID {
				t.Errorf("%q: got %q, matched %v, %v", text, id, matched, err)
			}
		}
	}
}

func TestMetricRemovalInvalidLocal(t *testing.T) {
	for _, text := range []string{
		"Remove the metric", "Remove the private metric", "Remove run.private", "Remove the Tests metric?",
		"Remove the Build metric and run tests", "Remove run.build then run checks", "Remove the Tools metric\nrun tests",
		"Remove the Last check metric from the first group",
	} {
		id, matched, err := requestedMetricRemoval(text)
		if !matched || id != "" || err == nil || !strings.Contains(err.Error(), "Remove") || strings.Contains(err.Error(), "private") {
			t.Errorf("expected a local correction for %q, got %q, matched %v, %v", text, id, matched, err)
		}
	}
}

func TestMetricRemovalLeavesAmbiguousEditsAlone(t *testing.T) {
	for _, text := range []string{"Remove tests", "Remove the Tools", "Remove Last build", "Remove the Build button", "Remove metric colors", "Can I remove the Tests metric?", "Remove these sections", "Remove the Tests group", "Replace Tests with Tools", "Remove unused files"} {
		id, matched, err := requestedMetricRemoval(text)
		if matched || err != nil || id != "" {
			t.Errorf("unexpectedly claimed %q", text)
		}
	}
}

func TestReplacementStillProtectsExplicitSource(t *testing.T) {
	_, _, matched, err := requestedMetricReplacement("Replace metric private with Tools")
	if !matched || err == nil {
		t.Fatal("explicit replacement should stay local")
	}
}
