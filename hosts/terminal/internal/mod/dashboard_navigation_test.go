package mod_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardNavigation(t *testing.T) {
	view := []mod.Component{{Kind: "group", Children: []mod.Component{
		{Kind: "navigate", Value: "mods.paused"},
		{Kind: "navigate", Value: "dashboards.saved"},
		{Kind: "navigate", Value: "agents.menu"},
		{Kind: "navigate", Value: "workflows.saved"},
		{Kind: "navigate", Value: "runs.menu"},
		{Kind: "navigate", Value: "agents.status"},
		{Kind: "navigate", Value: "agents.ask"},
		{Kind: "navigate", Value: "tasks.local"},
		{Kind: "navigate", Value: "tables.local"},
		{Kind: "navigate", Value: "project.files"},
		{Kind: "navigate", Value: "themes.preview"},
		{Kind: "navigate", Value: "layouts.saved"},
		{Kind: "navigate", Value: "tasks.open"},
		{Kind: "navigate", Value: "tasks.active"},
		{Kind: "navigate", Value: "tasks.pending"},
		{Kind: "navigate", Value: "tasks.completed"},
	}}}
	m, err := mod.Dashboard("Library", view)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.Commands, []mod.Command{{ID: "show", Label: "Show", Action: "render"}}) {
		t.Fatalf("navigation added commands: %+v", m.Commands)
	}
	outline, err := mod.DashboardOutline(m)
	want := []mod.DashboardPart{
		{Label: "Group"},
		{Depth: 1, Label: "Paused Mods", Detail: "Navigation"},
		{Depth: 1, Label: "Saved dashboards", Detail: "Navigation"},
		{Depth: 1, Label: "Agents", Detail: "Navigation"},
		{Depth: 1, Label: "Saved workflows", Detail: "Navigation"},
		{Depth: 1, Label: "Runs", Detail: "Navigation"},
		{Depth: 1, Label: "Agent activity", Detail: "Navigation"},
		{Depth: 1, Label: "Ask agents", Detail: "Navigation"},
		{Depth: 1, Label: "Project tasks", Detail: "Navigation"},
		{Depth: 1, Label: "Search tables", Detail: "Navigation"},
		{Depth: 1, Label: "Project files", Detail: "Navigation"},
		{Depth: 1, Label: "Preview theme", Detail: "Navigation"},
		{Depth: 1, Label: "Saved layouts", Detail: "Navigation"},
		{Depth: 1, Label: "Open tasks", Detail: "Navigation"},
		{Depth: 1, Label: "Active tasks", Detail: "Navigation"},
		{Depth: 1, Label: "Pending tasks", Detail: "Navigation"},
		{Depth: 1, Label: "Completed tasks", Detail: "Navigation"},
	}
	if err != nil || !reflect.DeepEqual(outline, want) {
		t.Fatalf("outline %v: %v", outline, err)
	}
	m.Commands = append(m.Commands, mod.Command{ID: "build", Label: "Build project", Action: "build"})
	if mod.Validate(m) == nil {
		t.Fatal("navigation accepted a command")
	}
}

func TestDashboardNavigationClosedVocabulary(t *testing.T) {
	for _, value := range []string{"", "MODS.PAUSED", "agents.running", "agents.menu ", "workflows.saved ", "WORKFLOWS.SAVED", "runs.menu ", "RUNS.MENU", "layouts.saved:Chat", "LAYOUTS.SAVED", "layouts.saved ", "THEMES.PREVIEW", "themes.preview ", "themes.preview:cobalt", "PROJECT.FILES", "project.files ", "project.files/private", "TABLES.LOCAL", "tables.local ", "tables.local/private", "TASKS.OPEN", "tasks.completed/private", "tasks.active ", "tasks.pending:other", "TASKS.LOCAL", "tasks.local ", "tasks.local/private", "AGENTS.ASK", "agents.ask ", "AGENTS.STATUS", "agents.status ", "mods.paused ", "/private/file", "https://private", "build", "mods.paused\x1b"} {
		_, err := mod.Dashboard("Library", []mod.Component{{Kind: "navigate", Value: value}})
		var problem *mod.DashboardCompatibilityError
		if !errors.As(err, &problem) || problem.Error() != "view[0].value · unknown destination · see ferro-tui mod capabilities" {
			t.Fatalf("unexpected diagnostic: %v", err)
		}
	}
	for _, node := range []mod.Component{{Label: "Custom"}, {Action: "build"}, {Binding: "mods.ready"}, {Tone: "accent"}, {Shortcut: "a"}, {Children: []mod.Component{}}, {Rows: [][]string{}}, {Columns: []string{}}} {
		node.Kind, node.Value = "navigate", "mods.paused"
		if _, err := mod.Dashboard("Library", []mod.Component{node}); err == nil {
			t.Errorf("unexpectedly accepted %+v", node)
		}
	}
}

func TestDestinationLabels(t *testing.T) {
	for id, want := range map[mod.DestinationID]string{
		mod.DestinationPausedMods:      "Paused Mods",
		mod.DestinationSavedDashboards: "Saved dashboards",
		mod.DestinationAgents:          "Agents",
		mod.DestinationSavedWorkflows:  "Saved workflows",
		mod.DestinationRuns:            "Runs",
		mod.DestinationAgentStatus:     "Agent activity",
		mod.DestinationAskAgents:       "Ask agents",
		mod.DestinationProjectTasks:    "Project tasks",
		mod.DestinationSearchTables:    "Search tables",
		mod.DestinationProjectFiles:    "Project files",
		"themes.preview":               "Preview theme",
		"layouts.saved":                "Saved layouts",
		"unknown":                      "",
	} {
		if label, ok := mod.DestinationLabel(id); label != want || ok != (want != "") {
			t.Fatalf("destination %s: %q %t", id, label, ok)
		}
	}
}

func TestTaskDestination(t *testing.T) {
	for id, want := range map[mod.DestinationID]mod.TaskScope{
		"tasks.local":     "",
		"tasks.open":      mod.TasksOpen,
		"tasks.active":    mod.TasksActive,
		"tasks.pending":   mod.TasksPending,
		"tasks.completed": mod.TasksCompleted,
	} {
		if got, ok := mod.TaskDestination(id); !ok || got != want {
			t.Errorf("%s returned %q, %v", id, got, ok)
		}
		if label, ok := mod.DestinationLabel(id); !ok || want != "" && label != string(want) {
			t.Errorf("label for %s: %q", id, label)
		}
	}
	for _, id := range []mod.DestinationID{"project.files", "tasks.foo", "tasks.open ", "tasks.active:board", "TASKS.PENDING", "workflow:tasks", "dashboard:tasks", ""} {
		if got, ok := mod.TaskDestination(id); ok || got != "" {
			t.Errorf("unexpected scope for %s: %q", id, got)
		}
	}
}
