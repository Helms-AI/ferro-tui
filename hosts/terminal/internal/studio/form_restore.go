package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func (w *workspace) stageFormRestore(text string) bool {
	name, matched, err := parseFormRestore(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if !w.canPreviewTemplate() {
		return true
	}
	e, err := w.verifiedWorkflowSource(name)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.previewPreviousWorkflow(*e) {
		w.draft.set("")
	}
	return true
}

// F9 can hold an older selection. Keep the original snapshot for the
// predecessor check even when the current file returns to the same digest.
func (w *workspace) previewPreviousWorkflow(e mod.Entry) bool {
	if !w.canPreviewTemplate() {
		return false
	}
	current := w.bindingEntry(e.ID, e.Path, mod.FormCapabilities().SchemaVersion)
	if current == nil || current.Digest != e.Digest {
		w.notice = revisionChanged
		return false
	}
	prior, err := e.PreviousForm()
	if err != nil {
		w.notice = err.Error()
		return false
	}
	retainFormSettings(&prior, e.Manifest)
	return w.openRevision(e, &prior)
}

// Live panes reconcile answers by field identity and compatible type.
func mayClearAnswers(before, after mod.Manifest) bool {
	for _, old := range before.Fields {
		if !slices.ContainsFunc(after.Fields, func(next mod.Field) bool {
			if old.ID != next.ID || old.Kind != next.Kind {
				return false
			}
			for _, v := range old.Options {
				if !slices.Contains(next.Options, v) {
					return false
				}
			}
			return true
		}) {
			return true
		}
	}
	return false
}
