package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// The provider receives the whole design, including inactive tabs.
func dashboardContentLabel(view []mod.Component) string {
	var text, lists, table bool
	var visit func([]mod.Component)
	visit = func(nodes []mod.Component) {
		for i := range nodes {
			switch nodes[i].Kind {
			case "text":
				text = true
			case "list":
				lists = true
			case "table":
				table = true
			}
			if len(nodes[i].Children) > 0 {
				visit(nodes[i].Children)
			}
		}
	}
	visit(view)
	switch {
	case text && lists && table:
		return "Includes text, lists and table data"
	case text && lists:
		return "Includes text and lists"
	case text && table:
		return "Includes text and table data"
	case lists && table:
		return "Includes lists and table data"
	case text:
		return "Includes text"
	case lists:
		return "Includes lists"
	case table:
		return "Includes table data"
	default:
		return "Includes layout and labels"
	}
}
