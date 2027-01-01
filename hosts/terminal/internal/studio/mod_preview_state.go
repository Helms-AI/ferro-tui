package studio

import (
	"slices"
	"strconv"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Carry navigation only. The next draw rebuilds geometry, visible shortcuts
// and click targets, and clamps the offset to the new content height.
func (v *draftPreview) revisedDashboard(m mod.Manifest) dashboardView {
	if v.entry.SchemaVersion != 2 || v.entry.ID != m.ID {
		return dashboardView{}
	}
	old := &v.dashboard
	next := dashboardView{scroll: old.scroll, tabs: make(map[string]int)}
	next.keepPreviewTabs(old, v.entry.View, m.View, "")
	if old.selected != "" && next.selected == "" {
		next.scroll = 0
	}
	return next
}

// Paths follow the renderer. Require matching ancestor groups and the same
// ordered tab headings so an index cannot silently select a different tab.
func (d *dashboardView) keepPreviewTabs(old *dashboardView, before, after []mod.Component, parent string) {
	for i := 0; i < min(len(before), len(after)); i++ {
		a, b := before[i], after[i]
		if a.Kind != b.Kind || a.Label != b.Label {
			continue
		}
		path := parent + "/" + strconv.Itoa(i)
		switch b.Kind {
		case "tabs":
			if !slices.EqualFunc(a.Children, b.Children, func(x, y mod.Component) bool { return x.Label == y.Label }) {
				continue
			}
			if tab, ok := old.tabs[path]; ok && tab >= 0 && tab < len(b.Children) {
				d.tabs[path] = tab
				if old.selected == path {
					d.selected = path
				}
			}
		case "group":
		default:
			continue
		}
		d.keepPreviewTabs(old, a.Children, b.Children, path)
	}
}
