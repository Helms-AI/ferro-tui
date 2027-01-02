package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDependencyTarget(t *testing.T) {
	w := sharedMetricHealthFixture(t)
	pulse := *w.modNamed("pulse")
	form, err := mod.PromptWorkflow("Private workflow")
	if err != nil {
		t.Fatal(err)
	}
	form.ID = "pulse"
	workflow := mod.Entry{Manifest: form, Path: "private/workflow", Digest: "digest-pulse", Disabled: true}
	if id, ok := dependencyTarget(workflow); !ok || id != "workflow:pulse" {
		t.Fatal("missing workflow identity", id)
	}
	if id, ok := dependencyTarget(pulse); !ok || id != "dashboard:pulse" {
		t.Fatal("missing dashboard identity", id)
	}
	if got := w.dashboardImpact(workflow); got != "" {
		t.Error("counted references to another kind", got)
	}
	workflow.Commands[0].Action = "test"
	cli := pulse
	cli.CLI = true
	invalid := pulse
	invalid.ID = "../private"
	for _, e := range []mod.Entry{workflow, cli, invalid, {Manifest: pulse.Manifest}} {
		if id, ok := dependencyTarget(e); ok || id != "" {
			t.Error("unexpected dependency", id)
		}
	}
}

func TestDashboardImpact(t *testing.T) {
	w := sharedMetricHealthFixture(t)
	pulse := *w.modNamed("pulse")
	w.modNamed("before").Name = "Private custom name"
	if got := w.dashboardImpact(pulse); got != "Available dashboards · before, after, mixed" {
		t.Error("expected external references only", got)
	}
	for _, id := range []string{"desk", "team"} {
		e := *w.modNamed("after")
		e.Path, e.ID = "private/"+id, id
		w.mods.entries = append(w.mods.entries, e)
	}
	if got := w.dashboardImpact(pulse); got != "Available dashboards · before, after, mixed +2 more" {
		t.Error("expected bounded impact", got)
	}
	w.modNamed("after").Disabled = true
	if got := w.dashboardImpact(pulse); got != "Available dashboards · before, mixed, desk +1 more" {
		t.Error("counted disabled source", got)
	}
	if got := w.dashboardImpact(*w.modNamed("after")); got != "" {
		t.Error("unexpected usage", got)
	}
}
