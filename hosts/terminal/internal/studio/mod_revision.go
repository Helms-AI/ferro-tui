package studio

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const revisionChanged = "Mod changed · reopen it before editing"

func canRevise(e mod.Entry) bool {
	return !e.Disabled && hasEditableDesign(e)
}

func hasEditableDesign(e mod.Entry) bool {
	if e.CLI || e.Problem != "" || e.Digest == "" {
		return false
	}
	return e.SchemaVersion == 2 || e.SchemaVersion == 1 && len(e.Fields) > 0 && len(e.Commands) == 1 && e.Commands[0].Action == "render"
}

// Resolve a unique installed target. An exact ID takes precedence over labels.
func (w *workspace) reviseNamed(name string) {
	e := w.modByName(name)
	if e == nil {
		w.notice = "Choose a Mod by name or ID · F9 to browse"
		return
	}
	if e.ID != name {
		for _, other := range w.mods.entries {
			if other.Path != e.Path && !other.Disabled && other.Problem == "" && strings.EqualFold(other.Name, name) {
				w.notice = "Multiple Mods match · choose an ID or use F9"
				return
			}
		}
	}
	if w.reviseMod(*e) {
		w.draft.set("")
	}
}

func (w *workspace) reviseMod(e mod.Entry) bool {
	return w.startRevision(e, nil)
}

func (w *workspace) previewPreviousDashboard(e mod.Entry) bool {
	if !w.canPreviewTemplate() {
		return false
	}
	previous, err := e.PreviousDashboard()
	if err != nil {
		w.notice = err.Error()
		return false
	}
	return w.startRevision(e, &previous)
}

func (w *workspace) startRevision(e mod.Entry, previous *mod.Manifest) bool {
	if !canRevise(e) {
		w.notice = "Choose a dashboard or a render-only form"
		return false
	}
	if w.busy != "" || w.confirm != nil || w.chat.waiting {
		w.notice = "Finish the current request first"
		return false
	}
	if w.provider().ID == "" && e.SchemaVersion != mod.DashboardCapabilities().SchemaVersion {
		w.notice = "Choose an agent to edit with Chat"
		return false
	}
	return w.openRevision(e, previous)
}

func (w *workspace) openRevision(e mod.Entry, previous *mod.Manifest) bool {
	return w.openVersion(e, previous, "Previous")
}

func (w *workspace) openVersion(e mod.Entry, previous *mod.Manifest, label string) bool {
	if !e.Current() {
		w.notice = revisionChanged
		return false
	}
	preview := revisionManifest(e)
	b := modBuilder{original: &e, boundOrigin: w.boundRevisionOrigin(&e)}
	if err := b.history.Push(preview); err != nil {
		w.notice = err.Error()
		return false
	}
	b.preview.update(preview)
	if previous != nil {
		if err := b.history.Push(*previous); err != nil {
			w.notice = err.Error()
			return false
		}
		b.comparison = previousDesign
		b.comparedLabel = label
		request := "Previous design"
		if label != "Previous" {
			request = "Compare design · " + label
		}
		b.showRevision(request, *previous)
	}
	w.mods.builder.stop()
	w.mods.builder = b
	w.menuAt(builderMenu)
	w.notice = ""
	return true
}

// Form IDs and compatible defaults stay local. New fields receive no defaults
// from the agent. A changed choice list can invalidate a prior default.
func retainFormSettings(m *mod.Manifest, original mod.Manifest) {
	m.Submit = original.Submit
	m.Commands[0].ID = original.Commands[0].ID
	for i, field := range m.Fields {
		m.Fields[i].Default = ""
		for _, old := range original.Fields {
			if old.ID == field.ID && old.Kind == field.Kind && (field.Kind != "select" || slices.Contains(field.Options, old.Default)) {
				m.Fields[i].Default = old.Default
				break
			}
		}
	}
}

// A bound revision belongs to one leaf, even if several panes display the same Mod.
// A Chat edit can target Status without moving focus or opening a second form.
func (w *workspace) boundRevisionOrigin(e *mod.Entry) *paneState {
	leaves := w.layout.leaves()
	if w.focus < 0 || w.focus >= len(leaves) {
		return nil
	}
	matches := func(current *mod.Entry) bool {
		return current != nil && current.ID == e.ID && current.Path == e.Path && current.Digest == e.Digest
	}
	n := leaves[w.focus]
	if e.SchemaVersion == 1 {
		if matches(w.boundForm(n)) {
			return n.local()
		}
		for _, leaf := range leaves {
			if leaf.Pane == "status" && matches(w.boundForm(leaf)) {
				return leaf.local()
			}
		}
	} else if matches(w.boundDashboard(n)) {
		return n.local()
	}
	return nil
}

func (w *workspace) revisionCurrent(origin *paneState, e *mod.Entry) bool {
	return (origin == nil || w.boundRevisionOrigin(e) == origin) && e.Current()
}

func (w *workspace) reviewRevision(m mod.Manifest, menu string) {
	b := &w.mods.builder
	e, origin := b.original, b.boundOrigin
	if !w.revisionCurrent(origin, e) {
		w.notice = revisionChanged
		return
	}
	if menu != "" && menu != e.Menu {
		w.notice = "Use F9 to move this Mod after saving"
		return
	}
	m.OpenKey = e.OpenKey
	m.ID, m.Name, m.Menu, m.Before, m.After = e.ID, e.Name, e.Menu, e.Before, e.After
	if err := mod.Validate(m); err != nil {
		w.notice = err.Error()
		return
	}
	before, err := json.MarshalIndent(e.Manifest, "", "  ")
	if err != nil {
		w.notice = err.Error()
		return
	}
	after, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		w.notice = err.Error()
		return
	}
	if string(before) == string(after) {
		w.notice = "No changes to save"
		return
	}
	source := string(after) + "\n"
	review := fmt.Sprintf("Update %q in %q?\n%s\nChat access will be off. Restore the previous version in F9.\n\n%s", e.Name, e.Menu, e.Path, revisionDiff(string(before), string(after)))
	dependencies := w.reviewDependencies(m)
	if details := append(dependencies.warnings, dependencies.projections...); len(details) > 0 {
		review = strings.Join(details, "\n") + "\n\n" + review
	}
	if mayClearAnswers(e.Manifest, m) {
		review = "Removed or changed fields may clear temporary answers.\n" + review
	}
	revision := b.history.Revision()
	w.ask(review, func() {
		if w.menu != builderMenu || b.original != e || b.history.Revision() != revision || !w.revisionCurrent(origin, e) {
			w.notice = revisionChanged
			return
		}
		if err := w.modCatalog().Save(e.Path, e.Digest, source); err != nil {
			w.notice = err.Error()
			return
		}
		*b = modBuilder{}
		w.reloadSavedMod(e.ID, e.Path, source)
		w.mods.reloadOrigin = origin
	})
}

// Show a single changed region with one surrounding line on each side.
// Comparing canonical JSON keeps the diff bounded and skips formatting noise.
func revisionDiff(before, after string) string {
	old, next := strings.Split(before, "\n"), strings.Split(after, "\n")
	var out strings.Builder
	start := 0
	for start < min(len(old), len(next)) && old[start] == next[start] {
		start++
	}
	if start > 0 {
		fmt.Fprintln(&out, " ", old[start-1])
	}
	end := 0
	for end < min(len(old), len(next))-start && old[len(old)-1-end] == next[len(next)-1-end] {
		end++
	}
	for _, line := range old[start : len(old)-end] {
		fmt.Fprintln(&out, "-", line)
	}
	for _, line := range next[start : len(next)-end] {
		fmt.Fprintln(&out, "+", line)
	}
	if end > 0 {
		fmt.Fprintln(&out, " ", old[len(old)-end])
	}
	return out.String()
}

func revisionManifest(e mod.Entry) mod.Manifest {
	preview := e.Manifest
	preview.ID, preview.Name, preview.Menu = "preview", "Preview", "Mods"
	preview.OpenKey = ""
	preview.Before, preview.After = "", ""
	return preview
}
