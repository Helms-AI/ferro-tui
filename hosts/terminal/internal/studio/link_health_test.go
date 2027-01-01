package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardsNeedingRepair(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex"}, {ID: "claude"}}
	w.prefs.Agent = "codex"
	entry := func(m mod.Manifest, id string) mod.Entry {
		m.ID, m.Name = id, "Name "+id
		return mod.Entry{Manifest: m, Path: "unregistered/" + id, Digest: "digest-" + id, Bindings: []mod.Binding{{Provider: "codex"}, {Provider: "claude"}}}
	}
	dashboard := func(id string, dests ...string) mod.Entry {
		t.Helper()
		group := mod.Component{Kind: "group"}
		for _, dest := range dests {
			group.Children = append(group.Children, mod.Component{Kind: "navigate", Value: dest})
		}
		m, err := mod.Dashboard("Board", []mod.Component{group})
		if err != nil {
			t.Fatal(err)
		}
		return entry(m, id)
	}
	form, err := mod.PromptWorkflow("Check changes")
	if err != nil {
		t.Fatal(err)
	}
	brief := entry(form, "brief")
	brief.Bindings = brief.Bindings[:1]
	disabled := dashboard("disabled", "dashboard:missing")
	disabled.Disabled = true
	collision := dashboard("collision", "workflow:missing")
	collision.Path = "unregistered/shared"
	unbound := dashboard("unsupported", "workflow:missing")
	unbound.Bindings = nil
	w.mods.entries = []mod.Entry{
		dashboard("zulu", "dashboard:missing", "workflow:missing"),
		dashboard("healthy", "dashboard:zulu", "workflow:brief"),
		dashboard("builtin", "runs.menu"), brief, disabled, unbound, collision, entry(form, "shared"),
		dashboard("alpha", "workflow:absent"),
		dashboard("wrong-kind", "dashboard:brief"),
		dashboard("duplicate", "dashboard:missing"), dashboard("duplicate", "workflow:missing"),
	}
	want := []libraryRef{{"Name zulu", "zulu", "unregistered/zulu", "digest-zulu"}, {"Name alpha", "alpha", "unregistered/alpha", "digest-alpha"}, {"Name wrong-kind", "wrong-kind", "unregistered/wrong-kind", "digest-wrong-kind"}}
	if got := w.dashboardsNeedingRepair(); !slices.Equal(got, want) {
		t.Fatalf("expected one entry per affected dashboard in catalog order, got %v", got)
	}
	w.prefs.Agent = "claude"
	want = slices.Insert(want, 1, libraryRef{"Name healthy", "healthy", "unregistered/healthy", "digest-healthy"})
	if got := w.dashboardsNeedingRepair(); !slices.Equal(got, want) {
		t.Fatalf("provider change not reflected: %v", got)
	}
	w.mods.entries = []mod.Entry{dashboard("ready", "workflow:brief"), entry(form, "brief")}
	if got := w.dashboardsNeedingRepair(); len(got) != 0 {
		t.Fatalf("stale issues after catalog refresh: %v", got)
	}
}
