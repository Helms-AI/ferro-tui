package studio

import (
	"errors"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Use the wizard's render-only forms without assigning a saved Mod identity.
func starterFormDraft(title string) (mod.Manifest, error) {
	return namedFormDraft(title, title)
}

func namedFormDraft(starter, title string) (mod.Manifest, error) {
	wizard := modWizard{name: title, menu: "Mods"}
	switch starter {
	case "Pull request review", "Mission planning":
		template := mod.PullRequestReviewTemplate
		if starter == "Mission planning" {
			template = mod.MissionPlanningTemplate
		}
		m, err := template()
		if err != nil {
			return mod.Manifest{}, err
		}
		m.Title = title
		return m, nil
	case "Greeting":
		wizard.kind = 0
	case "Status report":
		wizard.kind = 2
	default:
		return mod.Manifest{}, errors.New("Choose a supported starter form")
	}
	m := wizard.manifest()
	m.ID, m.Name = "preview", "Preview"
	if m.SchemaVersion != 1 || len(m.Commands) != 1 || m.Commands[0].Action != "render" {
		return mod.Manifest{}, errors.New("Starter form unavailable")
	}
	return m, nil
}
