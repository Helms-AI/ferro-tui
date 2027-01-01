package mod_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardCapabilities(t *testing.T) {
	want := mod.DashboardContract{
		SchemaVersion: 2, MaxDepth: 6, MaxComponents: 64,
		MaxMetricReferences: 4, MaxProjectedMetrics: 3,
		Components: []string{"group", "tabs", "text", "metric", "list", "table", "button", "navigate", "metrics"},
		Bindings:   []string{"workspace.files", "tools.ready", "run.check", "run.test", "run.build", "git.branch", "agents.running", "git.operation", "mods.ready", "mods.paused", "mods.disabled", "agents.activity"},
		Actions:    []string{"check", "test", "build"},
		References: []mod.DashboardReference{
			{Component: "navigate", Prefix: "workflow:", TargetSchema: 1, RenderOnly: true},
			{Component: "navigate", Prefix: "dashboard:", TargetSchema: 2},
			{Component: "metrics", Prefix: "dashboard:", TargetSchema: 2, MaxHops: 1},
		},
		Destinations: []string{"mods.paused", "dashboards.saved", "agents.menu", "workflows.saved", "runs.menu", "agents.status", "agents.ask", "tasks.local", "tables.local", "project.files", "themes.preview", "layouts.saved", "tasks.open", "tasks.active", "tasks.pending", "tasks.completed"},
	}
	got := mod.DashboardCapabilities()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("dashboard inventory = %+v, want %+v", got, want)
	}
	for _, binding := range got.Bindings {
		if _, err := mod.Dashboard("Metrics", []mod.Component{{Kind: "metric", Binding: binding}}); err != nil {
			t.Errorf("advertised metric %q rejected: %v", binding, err)
		}
	}
	for _, action := range got.Actions {
		m, err := mod.Dashboard("Buttons", []mod.Component{{Kind: "button", Action: action}})
		if err != nil || len(m.Commands) != 1 || m.Commands[0].Action != action {
			t.Errorf("advertised button %q: %v %v", action, m.Commands, err)
		}
	}
	for _, ref := range got.References {
		m, err := mod.Dashboard("Reference", []mod.Component{{Kind: ref.Component, Value: ref.Prefix + "release"}})
		if err != nil || len(m.Commands) != 1 || m.Commands[0].Action != "render" {
			t.Errorf("advertised reference %+v: %v %v", ref, m.Commands, err)
		}
	}
	got.References[0].Prefix = "private:"
	got.Destinations[0] = "private"
	got.Components[0], got.Bindings[0], got.Actions[0] = "shell", "private", "exec"
	if !reflect.DeepEqual(mod.DashboardCapabilities(), want) {
		t.Fatal("caller modified the host capability inventory")
	}
	for _, c := range []mod.Component{{Kind: "shell"}, {Kind: "metric", Binding: "private"}, {Kind: "button", Action: "exec"},
		{Kind: "metrics", Value: "workflow:release"},
		{Kind: "metrics", Value: "dashboard:"},
		{Kind: "navigate", Value: "private:release"},
		{Kind: "navigate", Value: "workflow:../release"},
		{Kind: "navigate", Value: "dashboard:release", Action: "test"}} {
		if _, err := mod.Dashboard("Invalid", []mod.Component{c}); err == nil {
			t.Errorf("caller expanded validation permissions %+v", c)
		}
	}
}

func TestDashboardCapabilitiesLimits(t *testing.T) {
	c := mod.DashboardCapabilities()
	if c.MaxComponents < 1 || c.MaxDepth < 1 {
		t.Fatal("missing limits")
	}
	line := mod.Component{Kind: "text", Value: "Hello"}
	group := func(children []mod.Component) []mod.Component {
		return []mod.Component{{Kind: "group", Children: children}}
	}
	deep := []mod.Component{line}
	for i := 1; i < c.MaxDepth; i++ {
		deep = group(deep)
	}
	wide := make([]mod.Component, c.MaxComponents)
	for i := range wide {
		wide[i] = line
	}
	for _, view := range [][]mod.Component{wide, deep} {
		m, err := mod.Dashboard("At limit", view)
		if err != nil || m.SchemaVersion != c.SchemaVersion {
			t.Errorf("advertised limit or version disagrees with validator: %v, version %d", err, m.SchemaVersion)
		}
		if _, err := mod.Dashboard("Over limit", group(view)); err == nil {
			t.Error("accepted one more level or component than advertised")
		}
	}
}

func TestGitOperationIsHostReported(t *testing.T) {
	const binding = "git.operation"
	m, err := mod.Dashboard("Git", []mod.Component{{Kind: "metric", Binding: binding}})
	if err != nil || len(m.Commands) != 1 || m.Commands[0].Action != "render" {
		t.Fatal("expected a render-only operation metric", err)
	}
	for _, component := range []mod.Component{
		{Kind: "metric", Binding: binding, Value: "Rebasing"},
		{Kind: "metric", Binding: binding, Action: "check"},
		{Kind: "button", Action: binding},
	} {
		if _, err := mod.Dashboard("Git", []mod.Component{component}); err == nil {
			t.Errorf("unexpected permission for %+v", component)
		}
	}
}

func TestDashboardMetricLimitsJSON(t *testing.T) {
	payload, err := json.Marshal(mod.DashboardCapabilities())
	if err != nil {
		t.Fatal(err)
	}
	var limits struct {
		References int `json:"max_metric_references"`
		Projected  int `json:"max_projected_metrics"`
	}
	if err := json.Unmarshal(payload, &limits); err != nil || limits.References != 4 || limits.Projected != 3 {
		t.Fatalf("unexpected metric limits %+v: %v", limits, err)
	}
}

func TestDashboardReferenceJSON(t *testing.T) {
	payload, err := json.Marshal(mod.DashboardCapabilities())
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		References json.RawMessage `json:"references"`
	}
	if err := json.Unmarshal(payload, &wire); err != nil {
		t.Fatal(err)
	}
	const want = `[{"component":"navigate","prefix":"workflow:","target_schema":1,"render_only":true},{"component":"navigate","prefix":"dashboard:","target_schema":2,"render_only":false},{"component":"metrics","prefix":"dashboard:","target_schema":2,"render_only":false,"max_hops":1}]`
	if string(wire.References) != want {
		t.Fatalf("references = %s, want %s", wire.References, want)
	}
}
