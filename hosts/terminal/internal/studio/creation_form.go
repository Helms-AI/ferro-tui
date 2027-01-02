package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Describe capabilities before inputs so approval requirements stay visible
// on short screens. The review never reads form answers or the template.
func formReviewDetails(m mod.Manifest) []string {
	rows := make([]string, 0, len(m.Commands)+len(m.Fields))
	renderOnly := len(m.Commands) > 0
	for _, cmd := range m.Commands {
		if cmd.Action != "render" {
			renderOnly = false
			break
		}
	}
	for _, cmd := range m.Commands {
		switch cmd.Action {
		case "render":
			kind := "Local output"
			if renderOnly {
				kind = "Render only"
			}
			rows = append(rows, cmd.Label+" · "+kind)
		case "exec":
			rows = append(rows, "Local program · Approval required")
		default:
			rows = append(rows, formReviewAction(cmd.Action))
		}
	}
	for _, field := range m.Fields {
		kind := "Unknown field"
		switch field.Kind {
		case "text":
			kind = "Text"
		case "select":
			kind = "Choice"
		case "toggle":
			kind = "Toggle"
		}
		rows = append(rows, field.Label+" · "+kind)
	}
	if m.ReviewQuestion != "" {
		rows = append(rows, "Agent question · Approval required", m.ReviewQuestion)
	}
	return rows
}

// The host determines the action and approval policy, even if a Mod gives
// its button a different label.
func formReviewAction(id string) string {
	for _, action := range spec.Actions {
		if action.ID != id {
			continue
		}
		switch action.Risk {
		case "inspect":
			return action.Label + " · On selection"
		case "execute", "write":
			return action.Label + " · Approval required"
		}
	}
	return "Unavailable action"
}
