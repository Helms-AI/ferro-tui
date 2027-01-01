package mod

import (
	"iter"
	"slices"
	"strings"
)

// DestinationID identifies a host-owned navigation target. Dashboards cannot supply its label or handler.
type DestinationID string

const (
	DestinationPausedMods      DestinationID = "mods.paused"
	DestinationSavedDashboards DestinationID = "dashboards.saved"
	DestinationAgents          DestinationID = "agents.menu"
	DestinationSavedWorkflows  DestinationID = "workflows.saved"
	DestinationRuns            DestinationID = "runs.menu"
	DestinationAgentStatus     DestinationID = "agents.status"
	DestinationAskAgents       DestinationID = "agents.ask"
	DestinationProjectTasks    DestinationID = "tasks.local"
	DestinationSearchTables    DestinationID = "tables.local"
	DestinationProjectFiles    DestinationID = "project.files"
	DestinationThemes          DestinationID = "themes.preview"
	DestinationSavedLayouts    DestinationID = "layouts.saved"
	DestinationOpenTasks       DestinationID = "tasks.open"
	DestinationActiveTasks     DestinationID = "tasks.active"
	DestinationPendingTasks    DestinationID = "tasks.pending"
	DestinationCompletedTasks  DestinationID = "tasks.completed"
)

type dashboardDestination struct {
	ID    DestinationID
	Label string
	scope TaskScope
}

var dashboardDestinations = [...]dashboardDestination{
	{ID: DestinationPausedMods, Label: "Paused Mods"},
	{ID: DestinationSavedDashboards, Label: "Saved dashboards"},
	{ID: DestinationAgents, Label: "Agents"},
	{ID: DestinationSavedWorkflows, Label: "Saved workflows"},
	{ID: DestinationRuns, Label: "Runs"},
	{ID: DestinationAgentStatus, Label: "Agent activity"},
	{ID: DestinationAskAgents, Label: "Ask agents"},
	{ID: DestinationProjectTasks, Label: "Project tasks"},
	{ID: DestinationSearchTables, Label: "Search tables"},
	{ID: DestinationProjectFiles, Label: "Project files"},
	{ID: DestinationThemes, Label: "Preview theme"},
	{ID: DestinationSavedLayouts, Label: "Saved layouts"},
	{ID: DestinationOpenTasks, Label: string(TasksOpen), scope: TasksOpen},
	{ID: DestinationActiveTasks, Label: string(TasksActive), scope: TasksActive},
	{ID: DestinationPendingTasks, Label: string(TasksPending), scope: TasksPending},
	{ID: DestinationCompletedTasks, Label: string(TasksCompleted), scope: TasksCompleted},
}

// DestinationLabel looks up the host label of a supported navigation link.
func DestinationLabel(id DestinationID) (string, bool) {
	for _, dest := range dashboardDestinations {
		if dest.ID == id {
			return dest.Label, true
		}
	}
	if theme, ok := ThemeTarget(id); ok {
		return "Preview " + theme.Name, true
	}
	if target, ok := WorkflowTarget(id); ok {
		return "Workflow · " + target, true
	}
	if target, ok := DashboardTarget(id); ok {
		return "Dashboard · " + target, true
	}
	return "", false
}

// WorkflowTarget parses a local workflow ID without looking it up or granting access.
func WorkflowTarget(id DestinationID) (string, bool) {
	return localTarget(id, workflowPrefix)
}

// DashboardTarget parses a local dashboard ID without looking it up or granting access.
func DashboardTarget(id DestinationID) (string, bool) {
	return localTarget(id, dashboardPrefix)
}

func localTarget(id DestinationID, prefix string) (string, bool) {
	target, ok := strings.CutPrefix(string(id), prefix)
	if !ok || !validID.MatchString(target) {
		return "", false
	}
	return target, true
}

// NavigationLinks yields every navigation target in view order, including
// repeated links and host menus, until the caller stops iterating.
func (m Manifest) NavigationLinks() iter.Seq[DestinationID] {
	view := m.View
	return func(yield func(DestinationID) bool) {
		hasDashboardComponent(view, func(node Component) bool {
			return node.Kind == dashboardNavigate && !yield(DestinationID(node.Value))
		})
	}
}

// DashboardDestinations lists host menus first, then the distinct theme, workflow and
// dashboard references in the supplied views. No installed Mods are enumerated.
func DashboardDestinations(manifests ...Manifest) []string {
	destinations := make([]string, len(dashboardDestinations))
	for i, dest := range dashboardDestinations {
		destinations[i] = string(dest.ID)
	}
	var links []string
	for _, m := range manifests {
		for id := range m.NavigationLinks() {
			_, workflow := WorkflowTarget(id)
			_, dashboard := DashboardTarget(id)
			_, theme := ThemeTarget(id)
			if workflow || dashboard || theme {
				links = append(links, string(id))
			}
		}
	}
	slices.Sort(links)
	return append(destinations, slices.Compact(links)...)
}

func (d dashboardDestination) taskScope() (TaskScope, bool) {
	return d.scope, d.scope != "" || d.ID == DestinationProjectTasks
}

// TaskDestination resolves links to the current dashboard's task list.
// An empty scope with a true result selects all tasks.
func TaskDestination(id DestinationID) (TaskScope, bool) {
	for _, dest := range dashboardDestinations {
		if dest.ID == id {
			return dest.taskScope()
		}
	}
	return "", false
}

// Group related IDs in diagnostics to keep all destinations within 192 bytes.
func destinationHints() []string {
	var prefixes []string
	groups := make(map[string][]string)
	for _, dest := range dashboardDestinations {
		prefix, name, _ := strings.Cut(string(dest.ID), ".")
		if _, ok := groups[prefix]; !ok {
			prefixes = append(prefixes, prefix)
		}
		groups[prefix] = append(groups[prefix], name)
	}
	for i, prefix := range prefixes {
		names := groups[prefix]
		label := names[0]
		if len(names) > 1 {
			label = "{" + strings.Join(names, ",") + "}"
		}
		prefixes[i] = prefix + "." + label
	}
	return prefixes
}
