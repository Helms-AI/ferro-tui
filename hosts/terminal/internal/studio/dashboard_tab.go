package studio

import (
	"errors"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func (w *workspace) dashboardForComposition(name string) (mod.Manifest, error) {
	e, err := w.verifiedDashboardSource(name)
	if err != nil {
		return mod.Manifest{}, err
	}
	if original := w.mods.builder.original; original != nil && (original.ID == e.ID || original.Path == e.Path) {
		return mod.Manifest{}, errors.New("Cannot add a dashboard to itself")
	}
	return e.Manifest, nil
}

func (w *workspace) composeTab(source dashboardTabSource, title string) error {
	b := &w.mods.builder
	switch source {
	case bundledTab:
		return b.history.AddDashboardTab(title)
	case savedTab:
		m, err := w.dashboardForComposition(title)
		if err != nil {
			return err
		}
		return b.history.AddSavedTab(m)
	case packTab:
		return b.history.AddPackTab(b.sections, title)
	default:
		return errors.New("Choose a dashboard to add")
	}
}

func (w *workspace) applyTabEdit(instruction string) bool {
	b := &w.mods.builder
	if b.preview.entry.SchemaVersion != 2 {
		return false
	}
	source, title, matched, err := requestedDashboardTab(instruction)
	if !matched {
		return false
	}
	if err == nil {
		err = w.composeTab(source, title)
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	next, _ := b.history.Current()
	b.recordRevision(next)
	// Show the new tab without changing the default tab of the saved design.
	d := &b.preview.dashboard
	d.selected = "/0"
	d.scroll = 0
	d.tabs = map[string]int{d.selected: len(next.View[0].Children) - 1}
	return true
}
