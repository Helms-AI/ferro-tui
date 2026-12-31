package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"

// Only an accepted source change advances this revision. Report payloads
// and completion times remain immutable for browsing and comparison.
func (w *workspace) sourceChanged(target *runner.Diagnostic) {
	w.runs.revision++
	w.runs.target = target
	if shown := w.runs.displayed; shown != nil {
		w.resultName = shown.title(w.runs.revision)
	}
	w.refresh()
}

func (r runEntry) stale(revision uint64) bool {
	switch r.id {
	case "check", "test", "build":
		return r.risk != "private" && r.revision < revision
	}
	return false
}

func (r runEntry) title(revision uint64) string {
	if r.stale(revision) {
		return "Stale · " + r.label
	}
	return r.label
}

func (w *workspace) recheck() {
	cmd, ok := w.lookup("check")
	if !ok || cmd.Risk == "private" {
		w.notice = "Check project unavailable"
		return
	}
	w.request(cmd)
}

// Capture the diagnostic with the proposal. Later navigation, comparisons
// and successful checks must not retarget a pending edit or its undo.
func (w *workspace) reviewTarget(path string) *runner.Diagnostic {
	if attempt := w.chat.inFlight; attempt != nil {
		return attempt.target
	}
	if w.chat.attached != nil {
		return w.chat.attached
	}
	if w.hasDiagnostics() {
		selected := w.diagnostics.items[w.diagnostics.selected]
		if selected.File == path {
			return &selected
		}
	}
	return nil
}

// Keep the original target for a retry if no reliable report was produced.
func (w *workspace) verifyCheck(result runner.Result) string {
	if !result.HasDiagnosticReport() {
		return "Could not match the original error"
	}
	original := *w.runs.target
	w.runs.target = nil
	if len(result.Diagnostics) == 0 {
		return "Original error cleared"
	}
	return w.matchDiagnostic(original, result.Diagnostics)
}

// Exact location and message take precedence. A match at a new location
// is meaningful only when there is a single candidate in the same file.
func (w *workspace) matchDiagnostic(original runner.Diagnostic, diagnostics []runner.Diagnostic) string {
	var moved runner.Diagnostic
	matches := 0
	for _, d := range diagnostics {
		path, err := w.relativeSource(d.File)
		if err != nil || path != original.File || d.Message != original.Message {
			continue
		}
		if d.Line == original.Line && d.Column == original.Column {
			return "Original error remains at " + location(original)
		}
		d.File = path
		moved = d
		matches++
	}
	if matches == 1 {
		return "Original error moved to " + location(moved)
	}
	return "Could not match the original error"
}
