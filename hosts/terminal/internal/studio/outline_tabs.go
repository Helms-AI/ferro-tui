package studio

import (
	"strconv"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Follow DashboardItems' preorder on a validated view, including inactive
// groups. Only strips on the selected path contribute preview state.
func outlineTabs(view []mod.Component, selected int) (map[string]int, string) {
	if selected < 0 {
		return nil, ""
	}
	var tabs map[string]int
	var innermost string
	var visit func([]mod.Component, string) int
	visit = func(nodes []mod.Component, parent string) int {
		for i, node := range nodes {
			if selected == 0 {
				return i
			}
			selected--
			if len(node.Children) == 0 {
				continue
			}
			path := parent + "/" + strconv.Itoa(i)
			child := visit(node.Children, path)
			if child < 0 {
				continue
			}
			if node.Kind == "tabs" {
				if tabs == nil {
					tabs = make(map[string]int)
					innermost = path
				}
				tabs[path] = child
			}
			return i
		}
		return -1
	}
	visit(view, "")
	return tabs, innermost
}
