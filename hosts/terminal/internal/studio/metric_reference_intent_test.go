package studio

import (
	"strings"
	"testing"
)

func TestMetricReferenceIntent(t *testing.T) {
	for _, tc := range []struct {
		text, name string
		remove     bool
	}{
		{"Add live metrics from dashboard Pulse", "Pulse", false},
		{"Remove live metrics from dashboard Pulse", "Pulse", true},
		{"Show metrics from dashboard Pulse", "Pulse", false},
		{" Please remove metrics from dashboard project-pulse. ", "project-pulse", true},
		{"please SHOW live metrics from dashboard Release Watch.", "Release Watch", false},
		{"Add metrics from dashboard \"Sales and QA\".", "Sales and QA", false},
		{"Add metrics from dashboard Déploiement", "Déploiement", false},
	} {
		name, remove, matched, err := parseMetricReference(tc.text)
		if !matched || err != nil || name != tc.name || remove != tc.remove {
			t.Errorf("%q: got %q, %t, %t, %v", tc.text, name, remove, matched, err)
		}
	}
}

func TestMetricReferenceCorrection(t *testing.T) {
	for _, text := range []string{
		"Add metrics from dashboard", "Show live metrics from dashboard.",
		"Remove metrics from dashboard Private and delete it",
		"Add metrics from dashboard Private; run tests", "Add metrics from dashboard \"Private",
		"Show metrics from dashboard Private\nthen save", "Show metrics from dashboard \"Private\nproject\"",
		"Add metrics from dashboard " + strings.Repeat("a", 81),
	} {
		name, _, matched, err := parseMetricReference(text)
		if !matched || err == nil || name != "" || strings.Contains(err.Error(), "Private") || !strings.Contains(err.Error(), "dashboard") {
			t.Errorf("%q: got %q, %t, %v", text, name, matched, err)
		}
	}
}

func TestMetricReferenceUnrelated(t *testing.T) {
	for _, text := range []string{"Add the file count", "Remove the Tests metric", "Add a link to dashboard Pulse", "Show metrics from logs", "Show metrics from dashboard.go", "Show metrics from dashboards", "Can you add metrics from dashboard Pulse?", "Build a dashboard showing metrics from dashboard Pulse."} {
		if name, remove, matched, err := parseMetricReference(text); matched || name != "" || remove || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
