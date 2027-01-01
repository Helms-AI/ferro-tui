package studio

import (
	"slices"

	"github.com/gdamore/tcell/v2"
)

// Persisted names are stable. Manifest ordering never assigns a shortcut.
// Only the ordinary panes are offered to generated layouts and the pane picker.
type paneDescriptor struct {
	id, home string
}

var paneCatalog = []paneDescriptor{
	{"chat", "Chat"}, {"files", "Project"}, {"source", "Project"}, {"tools", "Tools"},
	{"output", "Tools"}, {"status", ""}, {"review", ""},
}

var panes = func() []string {
	ids := make([]string, 0, len(paneCatalog))
	for _, p := range paneCatalog {
		ids = append(ids, p.id)
	}
	return ids
}()

type viewDescriptor struct {
	name   string
	key    tcell.Key
	layout node
}

var viewCatalog = []viewDescriptor{
	{"Chat", tcell.KeyF2, node{Split: "row", Ratio: 73, A: &node{Pane: "chat"}, B: &node{Pane: "status"}}},
	{"Project", tcell.KeyF3, node{Split: "row", Ratio: 23, A: &node{Pane: "files"}, B: &node{Split: "column", Ratio: 60, A: &node{Pane: "source"}, B: &node{Pane: "chat"}}}},
	{"Tools", tcell.KeyF4, node{Split: "row", Ratio: 34, A: &node{Pane: "tools"}, B: &node{Split: "column", Ratio: 40, A: &node{Pane: "status"}, B: &node{Pane: "output"}}}},
}

func validViews(names []string) bool {
	if !slices.Contains(names, "Chat") {
		return false
	}
	for i, name := range names {
		if slices.Contains(names[:i], name) || !slices.ContainsFunc(viewCatalog, func(v viewDescriptor) bool { return v.name == name }) {
			return false
		}
	}
	return true
}

func preset(name string) node {
	for _, v := range viewCatalog {
		if v.name == name {
			return v.layout.clone()
		}
	}
	return node{}
}

func homeView(pane string) string {
	for _, p := range paneCatalog {
		if p.id == pane && slices.Contains(spec.Views, p.home) {
			return p.home
		}
	}
	return ""
}
