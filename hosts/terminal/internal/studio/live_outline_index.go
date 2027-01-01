package studio

import (
	"strconv"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Match the painted path against DashboardItems' preorder, counting inactive
// branches too. Only the first colon separates the path from its destination.
func (d *dashboardView) outlineIndex(view []mod.Component) int {
	i := d.selection()
	if i < 0 || !d.visible(d.cells[i]) {
		return 0
	}
	cell := d.cells[i]
	target, action, _ := strings.Cut(cell.target, ":")
	if cell.count > 0 {
		target += "/" + strconv.Itoa(cell.tab)
	}
	index := 0
	var visit func([]mod.Component, string) bool
	visit = func(nodes []mod.Component, parent string) bool {
		for j, node := range nodes {
			path := parent + "/" + strconv.Itoa(j)
			if path == target {
				switch node.Kind {
				case "group":
					return cell.count > 0
				case "button":
					return node.Action == action
				case "navigate":
					return node.Value == action
				}
			}
			index++
			if len(node.Children) > 0 && visit(node.Children, path) {
				return true
			}
		}
		return false
	}
	if visit(view, "") {
		return index
	}
	return 0
}
