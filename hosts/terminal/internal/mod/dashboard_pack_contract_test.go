package mod

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDashboardPackCapabilities(t *testing.T) {
	c := DashboardPackCapabilities()
	raw, err := json.Marshal(c)
	const want = `{"pack_version":1,"dashboard_schema":2,"max_bytes":16384,"legacy_array_import":true,"default_export":"array"}`
	if err != nil || string(raw) != want {
		t.Fatalf("unexpected dashboard pack contract: %s %v", raw, err)
	}
	var bundled dashboardTemplatePack
	if err := decode([]byte(dashboardTemplateSource), &bundled); err != nil {
		t.Fatal(err)
	}
	if c.PackVersion != bundled.PackVersion || c.DashboardSchema != bundled.DashboardSchema || c.DashboardSchema != DashboardCapabilities().SchemaVersion {
		t.Fatal("bundled pack and host versions disagree")
	}
	legacy, err := json.Marshal(bundled.Templates)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeDashboardTemplates(legacy)
	if !c.LegacyArrayImport || c.DefaultExport != "array" || err != nil || len(got) != len(bundled.Templates) {
		t.Fatal("advertised legacy round trip failed", err)
	}
}

func TestDashboardPackCapabilityLimit(t *testing.T) {
	c := DashboardPackCapabilities()
	if c.MaxBytes < len(dashboardTemplateSource) {
		t.Fatal("bundle exceeds advertised limit")
	}
	exact := dashboardTemplateSource + strings.Repeat(" ", c.MaxBytes-len(dashboardTemplateSource))
	if _, err := decodeDashboardTemplates([]byte(exact)); err != nil {
		t.Fatal("at-limit pack rejected", err)
	}
	if got, err := decodeDashboardTemplates([]byte(exact + " ")); err == nil || got != nil {
		t.Fatal("oversize pack accepted")
	}
}
