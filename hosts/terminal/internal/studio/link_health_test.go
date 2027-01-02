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

func sharedMetricHealthFixture(t *testing.T) *workspace {
	t.Helper()
	w := fixture(t)
	w.agents = nil
	w.layout, w.focus = node{Pane: "chat"}, 0
	board := func(id string, nodes ...mod.Component) mod.Entry {
		t.Helper()
		m, err := mod.Dashboard("Private design", []mod.Component{{Kind: "group", Children: nodes}})
		if err != nil {
			t.Fatal(err)
		}
		m.ID, m.Name = id, id
		return mod.Entry{Manifest: m, Path: "private/" + id, Digest: "digest-" + id}
	}
	ref := func(id string) mod.Component { return mod.Component{Kind: "metrics", Value: "dashboard:" + id} }
	metric := mod.Component{Kind: "metric", Binding: "run.test", Label: "private test"}
	link := mod.Component{Kind: "navigate", Value: "dashboard:empty"}
	w.mods.entries = []mod.Entry{
		board("empty", mod.Component{Kind: "text", Value: "private data"}),
		board("before", ref("pulse"), link),
		board("pulse", metric, ref("pulse")),
		board("after", ref("pulse")),
		board("second", metric, ref("second")),
		board("other", ref("second")),
		board("mixed", link, ref("empty"), ref("missing"), ref("pulse"), ref("empty")),
		board("missing-only", ref("missing")),
		board("both", ref("missing"), mod.Component{Kind: "navigate", Value: "dashboard:missing"}),
	}
	return w
}

func TestSharedMetricHealth(t *testing.T) {
	w := sharedMetricHealthFixture(t)
	var ids []string
	for _, issue := range w.dashboardsNeedingRepair() {
		ids = append(ids, issue.id)
	}
	if !slices.Equal(ids, []string{"pulse", "second", "mixed", "missing-only", "both"}) {
		t.Fatalf("wrong order or cached self reference: %v", ids)
	}
	w.mods.entries[0].View = []mod.Component{{Kind: "metric", Binding: "run.test"}}
	w.mods.entries[6].View = []mod.Component{{Kind: "metrics", Value: "dashboard:empty"}}
	for _, issue := range w.dashboardsNeedingRepair() {
		if issue.id == "mixed" {
			t.Fatal("stale issue after source gained metrics")
		}
	}
}
