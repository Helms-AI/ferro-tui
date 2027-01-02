package mod

import (
	_ "embed"
	"errors"
	"strings"
)

// StarterCatalog describes the local workflow designs shipped with this host.
type StarterCatalog struct {
	Version    int               `json:"version"`
	FormSchema int               `json:"form_schema"`
	Starters   []WorkflowStarter `json:"starters"`
}

// WorkflowStarter exposes a stable identity and a complete Chat example.
type WorkflowStarter struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Prompt string `json:"prompt"`
}

//go:embed greeting.json
var greetingSource string

type starterDesign struct {
	WorkflowStarter
	load func() (Manifest, error)
}

var starterDesigns = [...]starterDesign{
	{WorkflowStarter{"status-report", "Status report", "Text and choices", "Build me a status report form"}, StatusReportTemplate},
	{WorkflowStarter{"greeting", "Greeting", "Text input", "Create a greeting form"}, bundledForm("Greeting", greetingSource)},
	{WorkflowStarter{"pull-request-review", "Pull request review", "Review workflow", "Build me a pull request review workflow"}, PullRequestReviewTemplate},
	{WorkflowStarter{"mission-planning", "Mission planning", "Reusable brief", "Create a mission planning workflow"}, MissionPlanningTemplate},
}

// WorkflowStarters returns an independent offline catalog.
func WorkflowStarters() StarterCatalog {
	result := StarterCatalog{Version: 1, FormSchema: formVersion, Starters: make([]WorkflowStarter, len(starterDesigns))}
	for i, d := range starterDesigns {
		result.Starters[i] = d.WorkflowStarter
	}
	return result
}

// StarterDraft creates a fresh draft from the starter with the given display name.
func StarterDraft(name, title string) (Manifest, error) {
	for _, s := range starterDesigns {
		if name != s.Title {
			continue
		}
		m, err := s.load()
		if err != nil {
			return Manifest{}, err
		}
		if s.ID == "greeting" {
			m.Template = strings.Replace(m.Template, "**Greeting**", "**"+title+"**", 1)
		}
		return m.WithTitle(title)
	}
	return Manifest{}, errors.New("Choose a supported starter form")
}
