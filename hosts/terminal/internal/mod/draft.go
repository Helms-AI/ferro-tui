package mod

import (
	"encoding/json"
	"errors"
	"slices"
)

const draftLimit = 20

// Draft keeps the last 20 previews in memory, including the current one.
// The zero value is empty. A draft never registers a Mod or invokes a command.
type Draft struct {
	history  []Manifest
	cursor   int
	revision uint64
}

// Push records a complete preview. Failed edits leave redo available.
func (d *Draft) Push(m Manifest) error {
	if err := Validate(m); err != nil {
		return err
	}
	if m.ID != "preview" || m.Name != "Preview" || m.Menu != "Mods" || m.OpenKey != "" || m.Before != "" || m.After != "" {
		return errors.New("draft identity and menu placement are reserved")
	}
	if m.SchemaVersion == formVersion && !renderOnlyForm(m) {
		return errors.New("drafts require a form with one render command")
	}
	// Match Catalog.Create, including its trailing newline.
	source, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if len(source)+1 > sourceLimit {
		return errors.New("manifest exceeds 16 KiB")
	}
	if len(d.history) > 0 {
		d.history = slices.Delete(d.history, d.cursor+1, len(d.history))
	}
	if len(d.history) == draftLimit {
		d.history = slices.Delete(d.history, 0, 1)
	}
	d.history = append(d.history, copyPreview(m))
	d.cursor = len(d.history) - 1
	d.revision++
	return nil
}

func copyPreview(m Manifest) Manifest {
	m.Fields = slices.Clone(m.Fields)
	for i := range m.Fields {
		m.Fields[i].Options = slices.Clone(m.Fields[i].Options)
	}
	m.Commands = slices.Clone(m.Commands)
	m.Commands[0].Args = nil // Draft actions cannot have arguments.
	m.View = cloneComponents(m.View)
	return m
}

// Current returns an independent copy of the selected preview.
func (d *Draft) Current() (Manifest, bool) {
	if len(d.history) == 0 {
		return Manifest{}, false
	}
	return copyPreview(d.history[d.cursor]), true
}

func (d *Draft) Undo() bool {
	if d.cursor == 0 {
		return false
	}
	d.cursor--
	d.revision++
	return true
}

func (d *Draft) Redo() bool {
	if d.cursor+1 >= len(d.history) {
		return false
	}
	d.cursor++
	d.revision++
	return true
}

// Revision advances on every successful change, including undo and redo.
func (d *Draft) Revision() uint64 { return d.revision }

// AddDashboardMetric appends a live metric to the current dashboard as one undoable edit.
func (d *Draft) AddDashboardMetric(binding string) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	if _, ok := LookupMetric(MetricID(binding)); !ok {
		return errors.New("Unknown dashboard metric")
	}
	if HasDashboardMetric(m.View, binding) {
		return errors.New("Metric already on dashboard")
	}
	m.View = append(m.View, Component{Kind: dashboardMetric, Binding: binding})
	return d.Push(m)
}

// HasDashboardMetric includes inactive tabs. Bound traversal even for
// malformed in-memory trees that have not been through validation.
func HasDashboardMetric(view []Component, binding string) bool {
	if binding == "" {
		return false
	}
	return hasDashboardComponent(view, func(node Component) bool {
		return node.Kind == dashboardMetric && node.Binding == binding
	})
}

func hasDashboardComponent(view []Component, matches func(Component) bool) bool {
	remaining := dashboardSize
	var visit func([]Component) bool
	visit = func(nodes []Component) bool {
		for _, node := range nodes {
			if remaining == 0 {
				return false
			}
			remaining--
			if matches(node) || visit(node.Children) {
				return true
			}
		}
		return false
	}
	return visit(view)
}

// UndoDepth returns the number of older designs still reachable by undo.
func (d *Draft) UndoDepth() int { return d.cursor }
