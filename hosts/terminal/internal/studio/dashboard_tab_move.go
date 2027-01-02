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

type tabEdit struct {
	title, rename string
	shortcut      *string
	position      mod.TabPosition
	component     mod.Component
}

func (w *workspace) parseTabEdit(instruction string) (tabEdit, bool, error) {
	if title, next, ok, err := requestedTabRename(instruction); ok {
		return tabEdit{title: title, rename: next}, true, err
	}
	if title, key, ok, err := requestedTabShortcut(instruction); ok {
		return tabEdit{title: title, shortcut: &key}, true, err
	}
	if title, position, ok, err := requestedTabMove(instruction); ok {
		return tabEdit{title: title, position: position}, true, err
	}
	text := strings.TrimSuffix(strings.TrimSpace(instruction), ".")
	if target := tabComponentTarget.FindStringSubmatchIndex(text); target != nil && metricReferenceStart.MatchString(text) {
		name, remove, _, err := parseMetricReference(text[:target[0]])
		title, valid := tabDestinationTitle(text, target)
		if err != nil || remove || !valid {
			return tabEdit{}, true, fmt.Errorf("Try “Add live metrics from dashboard Pulse to tab Checks”")
		}
		id, err := w.metricReferenceID(name)
		if err != nil {
			return tabEdit{}, true, err
		}
		return tabEdit{title: title, component: mod.Component{Kind: "metrics", Value: "dashboard:" + id}}, true, nil
	}
	title, c, matched, err := requestedTabComponent(instruction)
	return tabEdit{title: title, component: c}, matched, err
}

func (edit tabEdit) apply(d *mod.Draft) error {
	switch {
	case edit.rename != "":
		return d.RenameDashboardTab(edit.title, edit.rename)
	case edit.shortcut != nil:
		return d.SetDashboardTabShortcut(edit.title, *edit.shortcut)
	case edit.position != "":
		return d.MoveDashboardTab(edit.title, edit.position)
	default:
		return d.AddToDashboardTab(edit.title, edit.component)
	}
}

func (edit tabEdit) summary(label string, index, total int, change string) string {
	switch {
	case edit.rename != "":
		return edit.title + " → " + label
	case edit.shortcut != nil:
		if *edit.shortcut == "" {
			return label + " · Shortcut cleared"
		}
		return label + " · Shortcut " + *edit.shortcut
	case edit.position != "":
		return fmt.Sprintf("Moved %s to tab %d of %d", label, index+1, total)
	default:
		return label + " · " + change
	}
}

func (w *workspace) applyTargetedTabEdit(instruction string) bool {
	b := &w.mods.builder
	edit, matched, err := w.parseTabEdit(instruction)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if edit.title == "" {
		d := &b.preview.dashboard
		tabs := rootTabs(b.preview.entry.Manifest)
		i, painted := d.tabs["/0"]
		if !painted || len(d.cells) == 0 || i < 0 || i >= len(tabs) || d.selected != "/0" {
			w.notice = "Select a top-level tab or name it"
			return true
		}
		edit.title = tabs[i].Label
	}
	err = edit.apply(&b.history)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	m, _ := b.history.Current()
	b.recordRevision(m)
	title := edit.title
	if edit.rename != "" {
		title = edit.rename
	}
	for i, tab := range rootTabs(m) {
		if strings.ToLower(strings.TrimSpace(tab.Label)) == strings.ToLower(strings.TrimSpace(title)) {
			b.preview.selectRootTab(i)
			last := &b.turns[len(b.turns)-1]
			last.result = edit.summary(tab.Label, i, len(rootTabs(m)), last.result)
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

// During explicit history navigation, keep the same tab index only when
// exactly one heading changed and the entire tab content still matches.
func (v *draftPreview) renamedHistoryTab(next mod.Manifest) int {
	old, tabs := rootTabs(v.entry.Manifest), rootTabs(next)
	selected, ok := v.dashboard.tabs["/0"]
	if !ok || len(old) != len(tabs) || selected < 0 || selected >= len(old) {
		return -1
	}
	changed := false
	for i, tab := range old {
		if tab.Label != tabs[i].Label {
			if changed {
				return -1
			}
			changed = true
			tab.Label = tabs[i].Label
		}
		if !reflect.DeepEqual(tab, tabs[i]) {
			return -1
		}
	}
	if changed {
		return selected
	}
	return -1
}
