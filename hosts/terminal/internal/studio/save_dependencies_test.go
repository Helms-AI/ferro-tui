package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardDependencyWarnings(t *testing.T) {
	w := sharedMetricHealthFixture(t)
	nav := func(id string) mod.Component { return mod.Component{Kind: "navigate", Value: id} }
	shared := func(id string) mod.Component { return mod.Component{Kind: "metrics", Value: "dashboard:" + id} }
	m, err := mod.Dashboard("Review", []mod.Component{
		nav("runs.menu"), nav("workflow:brief"), nav("dashboard:pulse"),
		{Kind: "group", Children: []mod.Component{nav("workflow:brief"), nav("dashboard:empty"), shared("empty"), shared("empty"), shared("pulse"), shared("review")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.ID = "review"
	check := func(want ...string) {
		t.Helper()
		if got := w.reviewDependencies(m).warnings; !slices.Equal(got, want) {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	check("Workflow · brief · Missing", "Shared metrics · empty · No metrics", "Shared metrics · review · Self reference")
	form, err := mod.PromptWorkflow("Private prompt")
	if err != nil {
		t.Fatal(err)
	}
	form.ID = "brief"
	entries := slices.Clone(w.mods.entries)
	for i := range entries {
		switch entries[i].ID {
		case "pulse":
			entries[i].Disabled = true
		case "empty":
			entries[i].View = []mod.Component{{Kind: "metric", Binding: "run.test"}}
		}
	}
	w.mods.entries = append(entries, mod.Entry{Manifest: form, Path: "private/brief", Digest: "current"})
	m.ID = "other-review"
	check("Dashboard · pulse · Disabled", "Shared metrics · pulse · Disabled", "Shared metrics · review · Missing")
	refreshed := slices.Clone(w.mods.entries)
	for i := range refreshed {
		refreshed[i].Disabled = false
	}
	ready, err := mod.Dashboard("Ready", []mod.Component{{Kind: "metric", Binding: "run.test"}})
	if err != nil {
		t.Fatal(err)
	}
	ready.ID = "review"
	w.mods.entries = append(refreshed, mod.Entry{Manifest: ready, Path: "private/review", Digest: "reviewed"})
	check()
}
