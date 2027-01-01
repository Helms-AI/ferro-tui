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
	modID           string
	revision        uint64
	verification    string
	result          runner.Result
	at              time.Time
}
type runObservation struct {
	outcome  string
	revision uint64
	at       time.Time
}
type runBook struct {
	sources           map[string]sourceStamp
	startedAtRevision uint64
	revision          uint64
	target            *runner.Diagnostic
	displayed         *runEntry
	latest            []runEntry
	facts             map[string]runObservation
	active, browsing  bool
	progress          string
	held              *runEntry
}

func (w *workspace) recordRun(cmd runner.Command, result runner.Result, at time.Time) {
	const retained = 5
	result.Diagnostics = slices.Clone(result.Diagnostics)
	item := runEntry{id: cmd.ID, label: cmd.Label, risk: cmd.Risk, result: result, at: at}
	// Project reports in F7 are unfiltered. Other Mod results are tied to
	// the form that supplied their arguments, without retaining argv here.
	if req := w.mods.running; req != nil && !item.projectResult() {
		item.modID = req.source.ID
	}
	w.refreshSources()
	runs := &w.runs
	item.revision = runs.revision
	if runs.active {
		item.revision = runs.startedAtRevision
	}
	if cmd.ID == "check" && cmd.Risk != "private" && runs.target != nil && !item.stale(runs.revision) {
		item.verification = w.verifyCheck(result)
	}
	// The completed report replaces the live row in place. Keep an evicted
	// selection until this menu closes so Enter and r cannot change targets.
	if w.menu == "Runs" && w.choice == retained && len(runs.latest) == retained {
		oldest := runs.latest[retained-1]
		runs.held = &oldest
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
	runs.facts[cmd.ID] = runObservation{outcome: result.Outcome(), at: at, revision: item.revision}
}

func (w *workspace) lastRun(id string) (outcome string, at time.Time, ok bool) {
	fact, ok := w.runs.facts[id]
	return fact.outcome, fact.at, ok
}

func (r runEntry) summary() string {
	return fmt.Sprintf("%s · %s", r.result.Outcome(), r.result.Duration.Round(time.Millisecond))
}

func (r runEntry) status(revision uint64) string {
	if r.verification != "" && !r.stale(revision) {
		return r.verification + " · " + r.summary()
	}
	return r.title(revision) + " · " + r.summary()
}

func (r *runBook) reports() []runEntry {
	if r.held != nil {
		return append(slices.Clone(r.latest), *r.held)
	}
	return r.latest
}

func (w *workspace) showLive() {
	w.runs.browsing = false
	w.show("output")
	w.runs.displayed = nil
	w.resultName = w.busy
	w.output = w.runs.progress
	w.setDiagnostics(nil)
	w.scrollOutput(len(w.output))
}

func (w *workspace) showRun(item runEntry) {
	w.menuAt("")
	w.runs.browsing = w.runs.active
	w.show("output")
	w.displayReport(item)
}

func (w *workspace) finishTool(cmd runner.Command, result runner.Result, at time.Time) {
	w.recordRun(cmd, result, at)
	w.runs.active = false
	w.runs.progress = ""
	item := w.runs.latest[0]
	w.updateModChecks(item)
	if w.runs.browsing {
		w.runs.browsing = false
		w.notice = item.status(w.runs.revision) + " · F7 Runs"
		return
	}
	w.displayReport(item)
}

func (w *workspace) displayReport(item runEntry) {
	w.runs.displayed = &item
	w.resultName = item.title(w.runs.revision)
	w.output = item.result.Text
	w.setDiagnostics(item.result.Diagnostics)
	w.scrollOutput(0)
	if !w.runs.browsing {
		w.notice = item.status(w.runs.revision) + " · " + item.at.Format("15:04:05")
	}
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
	reports := w.runs.reports()
	if w.busy != "" || w.choice < 0 || w.choice >= len(reports) {
		return
	}
	item := reports[w.choice]
	cmd, ok := w.lookup(item.id)
	if !ok || item.risk != cmd.Risk {
		w.notice = "Tool unavailable or policy changed"
		return
	}
	w.menuAt("")
	w.request(cmd)
}

// Run history exposes no output, command arguments or executable paths.
// Only the host can bind a row to its report or re-authorize a rerun.
type runHistoryRow struct{ label, detail, clock string }
type runHistorySnapshot struct {
	entries  []runHistoryRow
	selected int
	active   bool
}

func (w *workspace) runHistorySnapshot() runHistorySnapshot {
	return w.historyForRuns(w.runs.reports())
}

func (w *workspace) historyForRuns(reports []runEntry) runHistorySnapshot {
	s := runHistorySnapshot{active: w.runs.active, selected: w.choice}
	if s.active {
		s.entries = append(s.entries, runHistoryRow{label: w.busy, detail: "Live"})
	}
	for _, item := range reports {
		detail := item.summary()
		if w.staleReport(item) {
			detail = "Stale · " + item.result.Outcome()
		}
		s.entries = append(s.entries, runHistoryRow{item.label, detail, item.at.Format("15:04:05")})
	}
	return s
}

func (s runHistorySnapshot) rows(cols int) []option {
	rows := make([]option, len(s.entries))
	for i, item := range s.entries {
		label, detail := item.label, item.detail
		if cols >= 56 && item.clock != "" {
			detail = item.clock + "   " + detail
		}
		if cols > 0 {
			label = fit(label, cols-6-width(detail))
		}
		rows[i] = option{label: label, detail: detail}
	}
	return rows
}

func (w *workspace) runOptions() []option {
	reports := w.runs.reports()
	s := w.historyForRuns(reports)
	rows := s.rows(0)
	start := 0
	if s.active {
		rows[0].choose = w.showLive
		start = 1
	}
	for i, item := range reports {
		rows[start+i].choose = func() { w.showRun(item) }
	}
	return rows
}

func (w *workspace) drawRuns(p painter, r rect) { w.runHistorySnapshot().draw(p, r) }
func (s runHistorySnapshot) draw(p painter, r rect) {
	if len(s.entries) == 0 {
		p.line(r, 2, "No runs in this session.", p.Muted, p.Canvas, false)
		p.line(r, 4, "F4  Open tools", p.Text, p.Canvas, false)
		return
	}
	subtitle := "This session · newest first"
	if s.active {
		subtitle = "Run in progress · newest first"
	}
	p.line(r, 1, subtitle, p.Muted, p.Canvas, false)
	r.y += 4
	r.h -= 4
	p.list(r, s.rows(r.w), s.selected, true)
}

func (w *workspace) runsFooter() string {
	switch {
	case w.runs.active:
		return "Enter Open  Ctrl+C Stop task  Esc Back"
	case len(w.runs.latest) == 0:
		return "Esc Back"
	case w.busy != "":
		return "Enter Open    Esc Back"
	default:
		return "↑ ↓ Select  Enter Open  r Rerun  Esc"
	}
}
