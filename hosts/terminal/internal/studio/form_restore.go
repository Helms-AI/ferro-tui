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
	e, err := w.uniqueModSource(name, "Choose a saved form · F9 to browse")
	if err != nil {
		w.notice = err.Error()
		return true
	}
	prior, err := e.PreviousForm()
	if err != nil {
		w.notice = err.Error()
		return true
	}
	retainFormSettings(&prior, e.Manifest)
	if w.openRevision(*e, &prior) {
		w.draft.set("")
	}
	return true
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
