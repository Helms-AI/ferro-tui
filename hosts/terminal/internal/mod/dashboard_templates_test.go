package mod

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestDashboardTemplates(t *testing.T) {
	templates, err := DashboardTemplates()
	if err != nil || len(templates) != 10 {
		t.Fatalf("wanted ten ready dashboards, got %d and %v", len(templates), err)
	}
	expected := []struct {
		title             string
		bindings, actions []string
	}{
		{"Project Pulse", []string{"run.build", "run.test"}, []string{"test"}},
		{"Tool Readiness", []string{"tools.ready", "workspace.files"}, []string{"render"}},
		{"Quality Checks", []string{"run.check", "run.test", "run.build"}, []string{"check", "test", "build"}},
		{"Git dashboard", []string{"git.branch", "git.operation", "run.check", "run.test"}, []string{"render"}},
		{"Agent monitor", []string{"agents.running", "agents.activity"}, []string{"render"}},
		{"Mod health", []string{"mods.ready", "mods.paused", "mods.disabled"}, []string{"render"}},
		{"Test monitor", []string{"run.test"}, []string{"test"}},
		{"Project board", []string{"git.branch", "agents.activity", "run.test", "run.check", "run.build"}, []string{"test"}},
		{"Project explorer", []string{"workspace.files", "git.branch", "git.operation"}, []string{"render"}},
		{"Workspace launcher", nil, []string{"render"}},
	}
	monitor := []Component{
		{Kind: "metric", Binding: "agents.running"},
		{Kind: "metric", Binding: "agents.activity"},
		{Kind: "text", Value: "Chat and side agents in this workspace."},
		{Kind: "navigate", Value: "agents.menu"},
	}
	if !reflect.DeepEqual(templates[4].View, monitor) {
		t.Fatal("expected request and activity metrics, workspace scope and Agents link")
	}
	health := []Component{
		{Kind: "metric", Binding: "mods.ready"},
		{Kind: "metric", Binding: "mods.paused"},
		{Kind: "metric", Binding: "mods.disabled"},
		{Kind: "navigate", Value: "mods.paused"},
	}
	if !reflect.DeepEqual(templates[5].View, health) {
		t.Fatal("expected three Mod counters and navigation to Paused Mods")
	}
	testMonitor := []Component{
		{Kind: "metric", Binding: "run.test"},
		{Kind: "navigate", Value: "runs.menu"},
		{Kind: "button", Action: "test"},
	}
	if !reflect.DeepEqual(templates[6].View, testMonitor) {
		t.Fatal("expected test status, Runs link and test button")
	}
	var draft Draft
	for i, template := range templates {
		want := expected[i]
		if template.Title != want.title || template.SchemaVersion != 2 {
			t.Fatalf("template %d: %s, v%d", i, template.Title, template.SchemaVersion)
		}
		if err := draft.Push(template); err != nil {
			t.Fatalf("%s invalid preview: %v", template.Title, err)
		}
		var bindings, actions []string
		var visit func([]Component)
		visit = func(nodes []Component) {
			for _, node := range nodes {
				if node.Binding != "" {
					bindings = append(bindings, node.Binding)
				}
				visit(node.Children)
			}
		}
		visit(template.View)
		for _, cmd := range template.Commands {
			if cmd.Program != "" || cmd.Args != nil || cmd.SHA256 != "" {
				t.Fatalf("executable in %s", want.title)
			}
			actions = append(actions, cmd.Action)
		}
		if !slices.Equal(bindings, want.bindings) || !slices.Equal(actions, want.actions) {
			t.Errorf("%s has bindings %v and actions %v", template.Title, bindings, actions)
		}
	}
}

func TestWorkspaceLauncherTemplate(t *testing.T) {
	templates, err := DashboardTemplates()
	if err != nil || len(templates) < 10 || templates[9].Title != "Workspace launcher" {
		t.Fatal("missing Workspace launcher", err)
	}
	launcher := templates[9]
	want := []Component{
		{Kind: "navigate", Value: "layouts.saved"},
		{Kind: "navigate", Value: "themes.preview"},
		{Kind: "navigate", Value: "dashboards.saved"},
		{Kind: "navigate", Value: "workflows.saved"},
		{Kind: "navigate", Value: "project.files"},
		{Kind: "navigate", Value: "agents.status"},
	}
	if !reflect.DeepEqual(launcher.View, want) || len(launcher.Commands) != 1 || launcher.Commands[0].Action != "render" {
		t.Fatal("expected six ordered links and only the render command")
	}
	launcher.View[0].Value = "modified"
	launcher.Commands[0].Action = "exec"
	next, err := DashboardTemplates()
	if err != nil || len(next) < 10 || !reflect.DeepEqual(next[9].View, want) || len(next[9].Commands) != 1 || next[9].Commands[0].Action != "render" {
		t.Fatal("editing one launcher changed a later preview", err)
	}
}

func TestProjectExplorerTemplate(t *testing.T) {
	templates, err := DashboardTemplates()
	if err != nil || len(templates) < 9 || templates[8].Title != "Project explorer" {
		t.Fatal("missing Project explorer", err)
	}
	want := []Component{
		{Kind: "navigate", Value: "project.files"},
		{Kind: "metric", Binding: "workspace.files"},
		{Kind: "metric", Binding: "git.branch"},
		{Kind: "metric", Binding: "git.operation"},
		{Kind: "navigate", Value: "runs.menu"},
	}
	if !reflect.DeepEqual(templates[8].View, want) {
		t.Fatal("expected Project files, live workspace and Git metrics, then Runs")
	}
	caps := DashboardCapabilities()
	for _, c := range want {
		if !slices.Contains(caps.Components, c.Kind) || c.Binding != "" && !slices.Contains(caps.Bindings, c.Binding) || c.Value != "" && !slices.Contains(caps.Destinations, c.Value) {
			t.Fatalf("unadvertised component %+v", c)
		}
	}
}

func TestProjectBoardTemplate(t *testing.T) {
	templates, err := DashboardTemplates()
	if err != nil || len(templates) < 8 {
		t.Fatal("missing Project board", err)
	}
	board := templates[7]
	want := []Component{{Kind: "tabs", Children: []Component{
		{Kind: "group", Label: "Work", Shortcut: "w", Children: []Component{
			{Kind: "metric", Binding: "git.branch"},
			{Kind: "navigate", Value: "workflows.saved"},
			{Kind: "navigate", Value: "tasks.local"},
		}},
		{Kind: "group", Label: "Agents", Shortcut: "a", Children: []Component{
			{Kind: "metric", Binding: "agents.activity"},
			{Kind: "navigate", Value: "agents.status"},
			{Kind: "navigate", Value: "agents.ask"},
		}},
		{Kind: "group", Label: "Checks", Shortcut: "c", Children: []Component{
			{Kind: "metric", Binding: "run.test"},
			{Kind: "metric", Binding: "run.check"},
			{Kind: "metric", Binding: "run.build"},
			{Kind: "navigate", Value: "runs.menu"},
			{Kind: "button", Action: "test"},
		}},
	}}}
	if !reflect.DeepEqual(board.View, want) {
		t.Fatal("unexpected Project board tabs or content")
	}
	var d Draft
	if err := d.Push(board); err != nil {
		t.Fatal(err)
	}
	if err := d.EditDashboardTask(TaskAdd, "Review changes"); err != nil {
		t.Fatal(err)
	}
	work := &want[0].Children[0]
	work.Children = append(work.Children, Component{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review changes", "To do"}}})
	if got, _ := d.Current(); !reflect.DeepEqual(got.View, want) || !reflect.DeepEqual(got.Commands, board.Commands) {
		t.Fatal("first task must only append a table in Work")
	}
}

func TestDashboardTemplatesIndependent(t *testing.T) {
	first, err := DashboardTemplates()
	if err != nil || len(first) == 0 || len(first[0].View) == 0 || len(first[0].View[0].Children) == 0 || len(first[0].Commands) == 0 {
		t.Fatal("missing live metrics or buttons", err)
	}
	expected := copyPreview(first[0])
	first[0].Title = "Altered"
	first[0].View[0].Children[0].Binding = "private"
	first[0].Commands[0].Action = "exec"
	next, err := DashboardTemplates()
	if err != nil || len(next) == 0 || !reflect.DeepEqual(next[0], expected) {
		t.Fatal("caller mutated a subsequent preview", err)
	}
}

func TestDashboardTemplatesStrict(t *testing.T) {
	const good = `{"title":"Available","view":[{"kind":"text","value":"Hello"}]}`
	valid, err := decodeDashboardTemplates([]byte("[" + good + "]"))
	if err != nil || len(valid) != 1 || valid[0].Title != "Available" {
		t.Errorf("valid source failed: %v", err)
	}
	for name, raw := range map[string]string{
		"empty":                  "[]",
		"null":                   "null",
		"trailing":               "[" + good + "] true",
		"duplicate property":     `[{"title":"A","Title":"B","view":[{"kind":"button","action":"check"}]}]`,
		"unknown property":       `[{"title":"A","view":[{"kind":"button","action":"check","program":"run"}]}]`,
		"manifest fields":        `[{"title":"A","view":[{"kind":"button","action":"check"}],"commands":[]}]`,
		"invalid later template": "[" + good + `,{"title":"B","view":[{"kind":"button","action":"exec"}]}]`,
		"ambiguous title":        "[" + good + "," + strings.Replace(good, "Available", " available ", 1) + "]",
		"duplicate title":        "[" + good + "," + good + "]",
		"over limit":             "[" + good + "]" + strings.Repeat(" ", sourceLimit),
	} {
		t.Run(name, func(t *testing.T) {
			templates, err := decodeDashboardTemplates([]byte(raw))
			if err == nil || templates != nil {
				t.Fatal("invalid template source returned a partial catalog")
			}
		})
	}
}
