package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var taskStatusLinks = regexp.MustCompile(`(?i)^(?:please +)?add +links +for +each +task +status\b`)

func (w *workspace) addTaskLinks(text string) bool {
	text = strings.TrimSpace(text)
	match := taskStatusLinks.FindString(text)
	if match == "" {
		return false
	}
	if match != strings.TrimSuffix(text, ".") {
		w.notice = "Try “Add links for each task status”"
		return true
	}
	b := &w.mods.builder
	if err := b.history.AddTaskStatusLinks(); err != nil {
		w.notice = err.Error()
		return true
	}
	before := b.preview.entry.Manifest
	next, _ := b.history.Current()
	b.recordRevision(next)
	// A board may have links on several tabs. Reveal a new one.
	existing := make(map[mod.DestinationID]bool)
	for id := range before.NavigationLinks() {
		existing[id] = true
	}
	items, _ := mod.DashboardItems(next)
	for i, item := range items {
		if item.Kind == "navigate" && !existing[item.Destination] {
			d := &b.preview.dashboard
			d.tabs, d.selected = outlineTabs(next.View, i)
			d.scroll = 0
			break
		}
	}
	return true
}
