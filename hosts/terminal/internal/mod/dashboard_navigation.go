package mod

import (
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
	return "", false
}

// WorkflowTarget parses a local workflow ID without looking it up or granting access.
func WorkflowTarget(id DestinationID) (string, bool) {
	target, ok := strings.CutPrefix(string(id), "workflow:")
	if !ok || !validID.MatchString(target) {
		return "", false
	}
	return target, true
}

// DashboardDestinations lists host menus first, then the distinct workflow
// references in the supplied views. No installed workflows are enumerated.
func DashboardDestinations(manifests ...Manifest) []string {
	destinations := make([]string, len(dashboardDestinations))
	for i, dest := range dashboardDestinations {
		destinations[i] = string(dest.ID)
	}
	var links []string
	for _, m := range manifests {
		hasDashboardComponent(m.View, func(node Component) bool {
			if node.Kind == dashboardNavigate {
				if _, ok := WorkflowTarget(DestinationID(node.Value)); ok {
					links = append(links, node.Value)
				}
			}
			return false
		})
	}
	slices.Sort(links)
	return append(destinations, slices.Compact(links)...)
}
