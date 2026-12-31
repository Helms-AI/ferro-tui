package studio

import "slices"

type comparisonCheckpoint struct {
	layout *layoutCheckpoint
	file   string
	tool   int
	report *outputCheckpoint
}

type outputCheckpoint struct {
	name, body  string
	diagnostics diagnosticList
	displayed   *runEntry
}

// Keep the original workspace through repeated comparisons, including a
// trip through Chat. The provider threads have their own session lifetime.
func (w *workspace) rememberWorkspace() {
	if w.parallel.prior != nil {
		return
	}
	saved := &comparisonCheckpoint{layout: w.saveLayout(), tool: w.tool}
	if w.file < len(w.files) {
		saved.file = w.files[w.file]
	}
	for _, n := range w.layout.leaves() {
		if n.Pane == "output" && (!w.runs.active || w.runs.browsing) {
			saved.report = &outputCheckpoint{name: w.resultName, body: w.output, diagnostics: w.diagnostics, displayed: w.runs.displayed}
			break
		}
	}
	w.parallel.prior = saved
}

func (w *workspace) backToWorkspace() {
	saved := w.parallel.prior
	if saved == nil {
		w.notice = "No comparison to return from"
		return
	}
	w.parallel.prior = nil
	w.restoreLayout(saved.layout)
	w.refreshSources()
	if i := slices.Index(w.files, saved.file); i >= 0 {
		w.file = i
		w.preview()
	}
	w.tool = min(saved.tool, max(0, len(w.commands)-1))
	if r := saved.report; r != nil {
		w.resultName, w.output, w.diagnostics = r.name, r.body, r.diagnostics
		w.runs.displayed = r.displayed
		if r.displayed != nil {
			w.resultName = r.displayed.title(w.runs.revision)
		}
		w.runs.browsing = w.runs.active
	}
	w.menuAt("")
	w.notice = "Workspace restored · F8 Agents"
}
