package studio

import (
	"fmt"
	"strings"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

// The form owns the input snapshot. It is never added to the F7 transcript
// or shared alongside the result. A new result replaces the whole snapshot.
type modResult struct {
	filterSummary string
	noMatches     bool
	command, tool string
	revision      uint64
	at            time.Time
	fields        map[string]string
}

func (f *modForm) setTemplate(id, body string, fields map[string]string) {
	f.result, f.renderID = body, id
	f.provenance = &modResult{command: id, fields: fields}
}

const staleCheck = "Stale result · Ctrl+T to check again"

// Templates have no side effects. Only a form that has already rendered one
// can update it here. All other actions require explicit invocation.
func (f *modForm) refreshTemplate(e *mod.Entry) {
	if f.renderID == "" || !f.inputsChanged() {
		return
	}
	fields := f.values()
	if v, err := e.PreviewTemplate(fields); err == nil {
		f.setTemplate(f.renderID, v.Template, fields)
	}
}

func (f *modForm) inputsChanged() bool {
	if f.provenance == nil {
		return false
	}
	for id, original := range f.provenance.fields {
		if field := f.fields[id]; field != nil && field.text() != original {
			return true
		}
	}
	return false
}

func (f *modForm) staleResult(revision uint64) string {
	if r := f.provenance; r != nil && f.renderID == "" && r.revision != revision {
		if r.tool == "check" {
			return staleCheck
		}
		return "Stale result · Run the action again"
	}
	if f.inputsChanged() {
		return "Stale result · Review inputs and run again"
	}
	return ""
}

// Reapply only local filters to a matching completed public operation. No
// form can launch another process by changing fields or receiving a report.
func (w *workspace) updateModChecks(run runEntry) {
	if !run.projectResult() || run.stale(w.runs.revision) {
		return
	}
	for id, f := range w.mods.forms {
		prior := f.provenance
		if prior == nil || prior.tool != run.id || w.mods.running != nil && w.mods.running.source.ID == id {
			continue
		}
		f.setToolResult(prior.command, f.values(), run)
	}
}

const noMatches = "No matching results"

func (f *modForm) setToolResult(id string, fields map[string]string, run runEntry) ([]runner.Diagnostic, bool) {
	result := run.result
	f.renderID = ""
	f.provenance = &modResult{command: id, tool: run.id, revision: run.revision, at: run.at, fields: fields}
	f.result = result.Text
	if !run.projectResult() {
		return nil, false
	}
	if fields["failures"] == "true" && !result.Failed {
		f.result = "No failures"
		return nil, false
	}
	query := strings.ToLower(strings.TrimSpace(fields["filter"]))
	if query == "" || result.HasDiagnosticReport() && len(result.Diagnostics) == 0 {
		return nil, false
	}
	var matches []runner.Diagnostic
	var lines []string
	unit, total := "diagnostics", len(result.Diagnostics)
	if result.Diagnostics != nil {
		for _, d := range result.Diagnostics {
			line := location(d) + " · " + d.Message
			if strings.Contains(strings.ToLower(line), query) {
				matches = append(matches, d)
				lines = append(lines, line)
			}
		}
	} else {
		unit = "lines"
		for line := range strings.SplitSeq(result.Text, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			total++
			if strings.Contains(strings.ToLower(line), query) {
				lines = append(lines, line)
			}
		}
	}
	if total == 1 {
		unit = strings.TrimSuffix(unit, "s")
	}
	f.provenance.filterSummary = fmt.Sprintf("%d of %d %s matched", len(lines), total, unit)
	f.result = result.Outcome() + " · " + f.provenance.filterSummary + "\n"
	f.provenance.noMatches = len(lines) == 0
	if f.provenance.noMatches {
		f.result += noMatches
	} else {
		f.result += strings.Join(lines, "\n")
	}
	return matches, true
}
