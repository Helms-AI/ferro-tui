package studio

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func rootTabs(m mod.Manifest) []mod.Component {
	if len(m.View) == 1 && m.View[0].Kind == "tabs" {
		return m.View[0].Children
	}
	return nil
}

func (v *draftPreview) selectRootTab(index int) {
	v.dashboard.tabs = map[string]int{"/0": index}
	v.dashboard.selected = "/0"
	v.dashboard.scroll = 0
}

func (w *workspace) applyTargetedTabEdit(instruction string) bool {
	b := &w.mods.builder
	title, key, shortcut, err := requestedTabShortcut(instruction)
	var position mod.TabPosition
	var move bool
	if !shortcut {
		title, position, move, err = requestedTabMove(instruction)
	}
	var component mod.Component
	if !move && !shortcut {
		var matched bool
		title, component, matched, err = requestedTabComponent(instruction)
		if !matched {
			return false
		}
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if title == "" {
		d := &b.preview.dashboard
		tabs := rootTabs(b.preview.entry.Manifest)
		i, painted := d.tabs["/0"]
		if !painted || len(d.cells) == 0 || i < 0 || i >= len(tabs) || d.selected != "/0" {
			w.notice = "Select a top-level tab or name it"
			return true
		}
		title = tabs[i].Label
	}
	if shortcut {
		err = b.history.SetDashboardTabShortcut(title, key)
	} else if move {
		err = b.history.MoveDashboardTab(title, position)
	} else {
		err = b.history.AddToDashboardTab(title, component)
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	m, _ := b.history.Current()
	b.recordRevision(m)
	for i, tab := range rootTabs(m) {
		if strings.ToLower(strings.TrimSpace(tab.Label)) == strings.ToLower(strings.TrimSpace(title)) {
			b.preview.selectRootTab(i)
			last := &b.turns[len(b.turns)-1]
			if shortcut {
				last.result = tab.Label + " · Shortcut " + key
				if key == "" {
					last.result = tab.Label + " · Shortcut cleared"
				}
			} else if move {
				last.result = fmt.Sprintf("Moved %s to tab %d of %d", tab.Label, i+1, len(rootTabs(m)))
			} else {
				last.result = tab.Label + " · " + last.result
			}
			break
		}
	}
	return true
}

// Only explicit history traversal may follow an exact tab across a reorder.
// A provider revision still discards uncertain selection and hit geometry.
func (v *draftPreview) movedHistoryTab(next mod.Manifest) int {
	old, tabs := rootTabs(v.entry.Manifest), rootTabs(next)
	i, ok := v.dashboard.tabs["/0"]
	if !ok || len(old) != len(tabs) || i < 0 || i >= len(old) {
		return -1
	}
	positions := make(map[string]int, len(tabs))
	for j, tab := range tabs {
		if _, exists := positions[tab.Label]; exists {
			return -1
		}
		positions[tab.Label] = j
	}
	found := -1
	for j, tab := range old {
		k, ok := positions[tab.Label]
		if !ok || !reflect.DeepEqual(tab, tabs[k]) {
			return -1
		}
		delete(positions, tab.Label)
		if j == i && k != i {
			found = k
		}
	}
	return found
}
