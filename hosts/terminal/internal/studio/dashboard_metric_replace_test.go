package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMetricReplacementByCatalog(t *testing.T) {
	bindings := mod.DashboardCapabilities().Bindings
	for i, id := range bindings {
		a, _ := mod.LookupMetric(mod.MetricID(id))
		b, _ := mod.LookupMetric(mod.MetricID(bindings[(i+1)%len(bindings)]))
		for _, text := range []string{
			"Replace the " + a.Title + " metric with " + b.Title,
			"Replace " + a.Discovery + " with " + b.Discovery,
			"Replace " + string(a.ID) + " with " + string(b.ID),
			"Please replace " + strings.ToUpper(a.Title) + " with the " + b.Discovery + " metric.",
		} {
			from, to, matched, err := requestedMetricReplacement(text)
			if err != nil || !matched || from != a.ID || to != b.ID {
				t.Errorf("%q: got %q to %q, matched %v, %v", text, from, to, matched, err)
			}
		}
	}
}

func TestMetricReplacementInvalidLocal(t *testing.T) {
	for _, text := range []string{
		"Replace the Tests metric", "Replace the Tests metric by Tools", "Replace the Tests metric Tools", "Replace Last build with", "Replace the fake metric with Tools",
		"Replace run.test with private.target", "Replace run.unknown with run.build",
		"Replace Tests with Tools and run tests", "Replace Tests with Tools with Check",
		"Replace the Build metric with Tools\nrun tests", "Replace run.test with run.test?",
	} {
		from, to, matched, err := requestedMetricReplacement(text)
		if !matched || from != "" || to != "" || err == nil || !strings.Contains(err.Error(), "with") || strings.Contains(err.Error(), "private.target") {
			t.Errorf("expected a local correction for %q, got %q to %q, matched %v, %v", text, from, to, matched, err)
		}
	}
}

func TestMetricReplacementLeavesOtherDesignsAlone(t *testing.T) {
	for _, text := range []string{"Can I replace Tests with Tools?", "Replace the title with Tests", "Replace the Build button with a link", "Replace tool icons", "Replace metric colors with blue", "Rename the Tests metric", "Add run.build", "Replaceable metric names", "Replace the table with a chart", "Replace the Tools group with a list"} {
		from, to, matched, err := requestedMetricReplacement(text)
		if matched || err != nil || from != "" || to != "" {
			t.Errorf("unexpectedly claimed %q", text)
		}
	}
}
