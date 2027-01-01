package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMetricDashboard(t *testing.T) {
	var all []mod.MetricID
	for _, binding := range mod.DashboardCapabilities().Bindings {
		all = append(all, mod.MetricID(binding))
	}
	for _, ids := range [][]mod.MetricID{{mod.MetricTest, mod.MetricBranch}, all} {
		var view []mod.Component
		for _, id := range ids {
			view = append(view, mod.Component{Kind: "metric", Binding: string(id)})
		}
		want, err := mod.Dashboard("Project metrics", view)
		if err != nil {
			t.Fatal(err)
		}
		got, err := mod.MetricDashboard(ids)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected ordered dashboard: %+v, %v", got, err)
		}
		got.View[0].Binding = "changed"
		again, err := mod.MetricDashboard(ids)
		if err != nil || !reflect.DeepEqual(again, want) {
			t.Fatal("shared or changed metric selection", err)
		}
	}
}

func TestMetricDashboardGuards(t *testing.T) {
	for _, ids := range [][]mod.MetricID{
		nil, {}, {mod.MetricBranch}, {mod.MetricCheck, mod.MetricCheck}, {mod.MetricTest, mod.MetricBranch, mod.MetricTest},
		{"", mod.MetricBuild}, {mod.MetricBuild, "private\x1b"}, {mod.MetricCheck, "RUN.TEST"}, {mod.MetricCheck, "run.test "},
	} {
		got, err := mod.MetricDashboard(ids)
		if err == nil || strings.Contains(err.Error(), "private") || !reflect.DeepEqual(got, mod.Manifest{}) {
			t.Fatal("expected safe rejection without partial draft", got, err)
		}
	}
}
