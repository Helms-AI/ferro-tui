package studio

import (
	"maps"
	"slices"
)

type draftReview struct {
	form     *modForm
	revision uint64
	values   map[string]string
}

func (w *workspace) reviewableDraft() bool {
	b := &w.mods.builder
	return b.stage == builderChat && b.original == nil && b.missing == nil && b.results == nil && b.preview.form != nil && b.preview.entry.ReviewQuestion != "" && b.history.Revision() > 0
}

func (w *workspace) draftReviewReady() bool {
	return w.reviewableDraft() && w.canAskAgents() && w.busy == "" && !w.chat.waiting && len(w.chat.queue) == 0 && !w.parallel.busy()
}

func (w *workspace) reviewDraft() {
	if !w.draftReviewReady() {
		w.notice = "Check Comparison in Settings and finish pending requests"
		return
	}
	selected, err := w.questionTargets(nil)
	if err != nil {
		w.notice = err.Error()
		return
	}
	b := &w.mods.builder
	v := &b.preview
	values := v.form.values()
	brief, err := v.entry.PreviewTemplate(values)
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.parallel.form = comparisonForm{
		draftReview: &draftReview{form: v.form, revision: b.history.Revision(), values: values},
		selected:    selected, roster: slices.Clone(w.agents),
		include: brief.Template != "", context: contextItem{label: v.entry.Title + " draft", body: brief.Template},
	}
	w.menuAt("Ask agents")
	w.query.set(v.entry.ReviewQuestion)
}

func (w *workspace) currentDraftReview(r *draftReview) bool {
	b := &w.mods.builder
	if w.menu != "Ask agents" || w.parallel.form.draftReview != r || !w.draftReviewReady() || r.form != b.preview.form || r.revision != b.history.Revision() || !maps.Equal(r.values, r.form.values()) {
		w.notice = "Draft or workspace changed · Review again"
		return false
	}
	return true
}
