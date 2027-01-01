package studio

import (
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
	next.keepPreviewTabs(old, v.entry.View, m.View, "", "", true)
	if old.selected != "" && next.selected == "" {
		next.scroll = 0
	}
	return next
}

// Match containers positionally. Within a strip, follow an unambiguous
// heading across one insertion or removal, including its nested strips.
func (d *dashboardView) keepPreviewTabs(old *dashboardView, before, after []mod.Component, oldParent, newParent string, visible bool) {
	for i := 0; i < min(len(before), len(after)); i++ {
		a, b := before[i], after[i]
		if a.Kind != b.Kind || a.Label != b.Label {
			continue
		}
		suffix := "/" + strconv.Itoa(i)
		from, to := oldParent+suffix, newParent+suffix
		switch b.Kind {
		case "group":
			d.keepPreviewTabs(old, a.Children, b.Children, from, to, visible)
		case "tabs":
			active, ok := old.tabs[from]
			if !ok || active < 0 || active >= len(a.Children) {
				continue
			}
			indices := previewTabIndices(a.Children, b.Children)
			if indices == nil || indices[active] < 0 {
				continue
			}
			d.tabs[to] = indices[active]
			if visible && old.selected == from {
				d.selected = to
			}
			for j, k := range indices {
				if k < 0 {
					continue
				}
				d.keepPreviewTabs(old, a.Children[j].Children, b.Children[k].Children, from+"/"+strconv.Itoa(j), to+"/"+strconv.Itoa(k), visible && j == active)
			}
		}
	}
}

// A rename, reorder or duplicate heading makes the mapping uncertain.
// Strips have at most eight tabs. A missing sibling maps to -1.
func previewTabIndices(before, after []mod.Component) []int {
	if len(before) > len(after)+1 || len(after) > len(before)+1 {
		return nil
	}
	positions := make(map[string]int, len(after))
	for i, c := range after {
		if _, exists := positions[c.Label]; exists {
			return nil
		}
		positions[c.Label] = i
	}
	seen := make(map[string]bool, len(before))
	indices := make([]int, len(before))
	last, matched := -1, 0
	for i, c := range before {
		if seen[c.Label] {
			return nil
		}
		seen[c.Label] = true
		indices[i] = -1
		if j, found := positions[c.Label]; found {
			if j <= last {
				return nil
			}
			indices[i], last = j, j
			matched++
		}
	}
	if matched != min(len(before), len(after)) {
		return nil
	}
	return indices
}
