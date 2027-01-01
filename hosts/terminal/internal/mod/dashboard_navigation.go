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
)

type dashboardDestination struct {
	ID    DestinationID
	Label string
}

var dashboardDestinations = [...]dashboardDestination{
	{DestinationPausedMods, "Paused Mods"},
	{DestinationSavedDashboards, "Saved dashboards"},
	{DestinationAgents, "Agents"},
	{DestinationSavedWorkflows, "Saved workflows"},
	{DestinationRuns, "Runs"},
	{DestinationAgentStatus, "Agent activity"},
	{DestinationAskAgents, "Ask agents"},
	{DestinationProjectTasks, "Project tasks"},
	{DestinationSearchTables, "Search tables"},
	{DestinationProjectFiles, "Project files"},
}

// DestinationLabel looks up the host label of a supported navigation link.
func DestinationLabel(id DestinationID) (string, bool) {
	for _, dest := range dashboardDestinations {
		if dest.ID == id {
			return dest.Label, true
		}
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

// DashboardDestinations lists host menus first, then the distinct workflow and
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
			if workflow || dashboard {
				links = append(links, string(id))
			}
		}
	}
	slices.Sort(links)
	return append(destinations, slices.Compact(links)...)
}
