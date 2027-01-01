package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestModHealthSnapshot(t *testing.T) {
	w := fixture(t)
	check := func(ready, paused, disabled string) {
		t.Helper()
		for key, want := range map[panelBinding]string{"mods.ready": ready, "mods.paused": paused, "mods.disabled": disabled} {
			got := w.observe(key)
			if got.value != want || got.at.IsZero() || got.stale {
				t.Fatalf("%s got %q want %q", key, got.value, want)
			}
		}
	}
	if got := w.observe("mods.ready"); got.value != "" {
		t.Fatal("reported counts before first scan")
	}
	w.mods.scanned = true
	check("0", "0", "0")
	w.mods.entries = []mod.Entry{
		{Path: "private"},
		{Problem: "private"},
		{Bindings: []mod.Binding{{Problem: "secret"}, {Problem: "secret"}}},
		{Disabled: true, Problem: "secret"},
	}
	check("1", "2", "1")
	w.mods.entries = append([]mod.Entry(nil), w.mods.entries...)
	w.mods.entries[2].Bindings = nil
	check("2", "1", "1")
	w.mods.issue = "private"
	if got := w.observe("mods.ready"); !got.stale || got.value != "2" {
		t.Fatal("last good snapshot should be stale")
	}
	w.mods.issue = ""
	w.mods.entries = nil
	check("0", "0", "0")
}
func TestModHealthMetricEditing(t *testing.T) {
	for input, want := range map[string]string{"Add paused Mods": "mods.paused", "Add ready Mods": "mods.ready", "Add disabled Mods": "mods.disabled"} {
		if got, ok := requestedDashboardMetric(input); !ok || got != want {
			t.Errorf("%s: %q", input, got)
		}
	}
	if _, ok := requestedDashboardMetric("Add paused Mods and start them"); ok {
		t.Fatal("matched compound request")
	}
}
