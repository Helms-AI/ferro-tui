package studio

import (
	"fmt"
	"slices"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

// History keeps bounded reports, never command arguments or file contents
// beyond what the tool returned. Dashboard facts live independently.
type runEntry struct {
	id, label, risk string
	result          runner.Result
	at              time.Time
}
type runObservation struct {
	outcome string
	at      time.Time
}
type runBook struct {
	latest []runEntry
	facts  map[string]runObservation
	active bool
}

func (w *workspace) recordRun(cmd runner.Command, result runner.Result, at time.Time) {
	const retained = 5
	result.Diagnostics = slices.Clone(result.Diagnostics)
	item := runEntry{id: cmd.ID, label: cmd.Label, risk: cmd.Risk, result: result, at: at}
	runs := &w.runs
	if w.menu == "Runs" && len(runs.latest) > 0 {
		// A completion while browsing should not unexpectedly change the action
		// under the cursor. The oldest entry may just have been evicted.
		w.choice = min(retained-1, w.choice+1)
	}
	runs.latest = slices.Insert(runs.latest, 0, item)
	if len(runs.latest) > retained {
		runs.latest = slices.Delete(runs.latest, retained, len(runs.latest))
	}
	if cmd.Risk == "private" || !slices.ContainsFunc(spec.Actions, func(a runner.Command) bool { return a.ID == cmd.ID }) {
		return
	}
	if runs.facts == nil {
		runs.facts = make(map[string]runObservation)
	}
	runs.facts[cmd.ID] = runObservation{outcome: result.Outcome(), at: at}
}

func (w *workspace) lastRun(id string) (outcome string, at time.Time, ok bool) {
	fact, ok := w.runs.facts[id]
	return fact.outcome, fact.at, ok
}

func (r runEntry) summary() string {
	return fmt.Sprintf("%s · %s", r.result.Outcome(), r.result.Duration.Round(time.Millisecond))
}

func (w *workspace) showRun(item runEntry) {
	if w.runs.active {
		return
	}
	w.show("output")
	w.displayReport(item)
}

func (w *workspace) displayReport(item runEntry) {
	w.resultName = item.label
	w.output = item.result.Text
	w.setDiagnostics(item.result.Diagnostics)
	w.scrollOutput(0)
	w.notice = fmt.Sprintf("%s · %s · %s", item.label, item.summary(), item.at.Format("15:04:05"))
}

func (w *workspace) scrollOutput(position int) {
	for _, pane := range w.layout.leaves() {
		if pane.Pane == "output" {
			pane.local().scroll = position
		}
	}
}

// Re-resolve the action and collect fresh input. This goes through exactly the
// same permissions and private-executable verification as a first invocation.
func (w *workspace) rerun() {
	if w.busy != "" || w.choice < 0 || w.choice >= len(w.runs.latest) {
		return
	}
	item := w.runs.latest[w.choice]
	cmd, ok := w.lookup(item.id)
	if !ok || item.risk != cmd.Risk {
		w.notice = "Tool unavailable or policy changed"
		return
	}
	w.menuAt("")
	w.request(cmd)
}

func (w *workspace) drawRuns(p painter, r rect) {
	if len(w.runs.latest) == 0 {
		if w.runs.active {
			p.line(r, 2, "First run in progress.", p.Muted, p.Canvas, false)
			return
		}
		p.line(r, 2, "No runs in this session.", p.Muted, p.Canvas, false)
		p.line(r, 4, "F4  Open tools", p.Text, p.Canvas, false)
		return
	}
	subtitle := "This session · newest first"
	if w.runs.active {
		subtitle = "Finish task to open past runs"
	}
	p.line(r, 1, subtitle, p.Muted, p.Canvas, false)
	rows := w.options()
	// The outcome and elapsed time must fit even in a 40-column terminal.
	for i := range rows {
		if r.w >= 56 {
			rows[i].detail = w.runs.latest[i].at.Format("15:04:05") + "   " + rows[i].detail
		}
		rows[i].label = fit(rows[i].label, r.w-6-width(rows[i].detail))
	}
	r.y += 4
	r.h -= 4
	p.list(r, rows, w.choice, true)
}

func (w *workspace) runsFooter() string {
	switch {
	case w.runs.active:
		return "Ctrl+C Stop task    Esc Back"
	case len(w.runs.latest) == 0:
		return "Esc Back"
	case w.busy != "":
		return "Enter Open    Esc Back"
	default:
		return "↑ ↓ Select  Enter Open  r Rerun  Esc"
	}
}
