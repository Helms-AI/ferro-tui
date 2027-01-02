package mod_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestHostContracts(t *testing.T) {
	want := mod.ContractCatalog{
		Version: 1, Themes: mod.ThemeCapabilities(), Dashboard: mod.DashboardCapabilities(), Form: mod.FormCapabilities(),
		Tasks: mod.TaskCapabilities(), Panes: mod.PaneCapabilities(),
		DashboardPack: mod.DashboardPackCapabilities(), WorkflowTemplate: mod.WorkflowTemplateCapabilities(),
	}
	for _, binding := range want.Dashboard.Bindings {
		metric, ok := mod.LookupMetric(mod.MetricID(binding))
		if !ok {
			t.Fatal("missing public metric", binding)
		}
		want.Metrics = append(want.Metrics, metric)
	}
	got := mod.HostContracts()
	if !reflect.DeepEqual(got, want) {
		t.Fatal("catalog differs from public capabilities")
	}
	got.Dashboard.Bindings[0] = "changed"
	got.Dashboard.References[0].Prefix = "changed"
	got.Form.FieldKinds[0] = "changed"
	got.Tasks.Views[0].Statuses[0] = "changed"
	got.Panes.Slots[0].ID = "changed"
	got.Metrics[0].Title = "changed"
	if !reflect.DeepEqual(mod.HostContracts(), want) {
		t.Fatal("mutation escaped contract snapshot")
	}
}

func TestHostContractsJSON(t *testing.T) {
	raw, err := json.Marshal(mod.HostContracts())
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	keys := []string{"version", "dashboard", "form", "tasks", "panes", "dashboard_pack", "workflow_template", "metrics", "themes"}
	if len(fields) != len(keys) {
		t.Fatal("unexpected catalog fields", string(raw))
	}
	for _, key := range keys {
		if _, ok := fields[key]; !ok {
			t.Fatal("missing contract key", key)
		}
	}
	var metrics []map[string]string
	if err := json.Unmarshal(fields["metrics"], &metrics); err != nil {
		t.Fatal(err)
	}
	catalog := mod.HostContracts()
	if len(metrics) == 0 || len(metrics) != len(catalog.Metrics) {
		t.Fatal("missing metrics")
	}
	for i, m := range catalog.Metrics {
		want := map[string]string{"id": string(m.ID), "title": m.Title, "discovery": m.Discovery}
		if !reflect.DeepEqual(metrics[i], want) {
			t.Fatal("unexpected metric keys", metrics[i])
		}
	}
}
