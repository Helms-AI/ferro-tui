package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMetricRollupIntent(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"Build a dashboard with live metrics from dashboard Desk", []string{"Desk"}},
		{"Create a dashboard with live metrics from dashboards Desk and Build status", []string{"Desk", "Build status"}},
		{"Create a dashboard with live metrics from dashboards Desk and Pulse", []string{"Desk", "Pulse"}},
		{"Build a dashboard with live metrics from dashboards One, Two and Three", []string{"One", "Two", "Three"}},
		{`Please build me a dashboard with live metrics from dashboards "Ops and QA", Déploiement, and release-gate.`, []string{"Ops and QA", "Déploiement", "release-gate"}},
		{`CREATE a dashboard with live metrics from dashboard "Build and Test"`, []string{"Build and Test"}},
	} {
		got, matched, err := parseMetricRollup(tc.input)
		if !matched || err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%q: got %q, %v, %v", tc.input, got, matched, err)
		}
	}
}

func TestMetricRollupCorrections(t *testing.T) {
	const prefix = "Build a dashboard with live metrics from "
	names := []string{"One", "Two", "Three", "Four", "Five"}
	max := mod.DashboardCapabilities().MaxMetricReferences
	if got, matched, err := parseMetricRollup(prefix + "dashboards " + strings.Join(names[:max], ", ")); err != nil || !matched || len(got) != max {
		t.Fatal("at limit", got, matched, err)
	}
	for _, tail := range []string{
		"dashboard", "dashboards.", "dashboard Private and save", "dashboards Private and save", "dashboards Private and delete it", "dashboard Private then save", "dashboard Private; run tests",
		"dashboard Private\nthen save", "dashboards One, ,Two", "dashboards One and", "dashboards One or Two", "dashboards One and Two and run tests",
		"dashboard ../Private", `dashboard "Private`, `dashboard ""`, "dashboard " + strings.Repeat("a", 81), "dashboards " + strings.Join(names[:max+1], ", "),
	} {
		got, matched, err := parseMetricRollup(prefix + tail)
		if !matched || err == nil || len(got) != 0 || strings.Contains(err.Error(), "Private") {
			t.Errorf("%q: got %q, %v, %v", tail, got, matched, err)
		}
	}
}
func TestMetricRollupUnrelated(t *testing.T) {
	for _, input := range []string{"Add live metrics from dashboard Desk", "Build a dashboard with live metrics from logs", "Build a dashboard with live metrics from dashboard.go", "Build a dashboard with test metrics", "How do I create a dashboard with live metrics from dashboard Desk?"} {
		if got, matched, err := parseMetricRollup(input); matched || len(got) != 0 || err != nil {
			t.Errorf("claimed %q", input)
		}
	}
}
