package studio

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

// Reports are local view state. The prompt, retries, saves and clipboard use
// only the original message body. Eviction releases the corresponding report.
type reportState string

const (
	requestRunning  reportState = "Running"
	requestComplete reportState = "Complete"
	requestCanceled reportState = "Canceled"
	requestFailed   reportState = "Failed"
)

// Capture the validated display choices when building the request. The CLI
// may resolve aliases differently, or omit its reported model altogether.
type requestSettings struct {
	model, effort string
}

func (w *workspace) requestSettings(id string) requestSettings {
	settings := requestSettings{model: w.configuredModel(id)}
	if len(effortChoices(id)) > 0 {
		settings.effort = w.prefs.effort(id)
	}
	return settings
}

type requestReport struct {
	requested requestSettings
	details   agent.Details
	started   time.Time
	state     reportState
	side      bool
}

func closedReport(d agent.Details, started time.Time, side, stopped, interrupted bool, err error) *requestReport {
	state := requestComplete
	if stopped || errors.Is(err, context.Canceled) {
		state = requestCanceled
	} else if interrupted {
		state = requestFailed
	}
	return &requestReport{details: d, started: started, state: state, side: side}
}

func tokenCount(n int64) string {
	digits := strconv.FormatInt(n, 10)
	if len(digits) < 5 {
		return digits
	}
	first := (len(digits)-1)%3 + 1
	var result strings.Builder
	result.WriteString(digits[:first])
	for i := first; i < len(digits); i += 3 {
		result.WriteByte(',')
		result.WriteString(digits[i : i+3])
	}
	return result.String()
}
func elapsedLabel(ms int64) string {
	if ms < 1000 {
		return strconv.FormatInt(ms, 10) + " ms"
	}
	return strconv.FormatFloat(float64(ms)/1000, 'f', -1, 64) + " s"
}
func costLabel(cost float64) string {
	if cost < 1e-9 {
		return strconv.FormatFloat(cost, 'f', -1, 64)
	}
	return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(cost, 'f', 10, 64), "0"), ".")
}

type reportList struct {
	current []*requestReport
	older   []*requestReport
}

func (l *reportList) collect(history []turn, latest *requestReport) {
	if latest != nil {
		l.current = append(l.current, latest)
	}
	for _, t := range slices.Backward(history) {
		if t.report != nil && t.report != latest {
			l.older = append(l.older, t.report)
		}
	}
}
func (w *workspace) mainReport() *requestReport {
	if w.details.ProviderID == "" {
		return nil
	}
	if w.chat.ctx != nil {
		return &requestReport{requested: w.requested, details: w.details, started: w.started, state: requestRunning}
	}
	if n := len(w.history); n > 0 && w.history[n-1].report != nil {
		return w.history[n-1].report
	}
	if prior := w.inspector.previous[w.details.ProviderID]; prior != nil {
		return prior
	}
	return &requestReport{details: w.details, state: requestComplete}
}
func (w *workspace) reports(id string) reportList {
	var result reportList
	if id == w.provider().ID {
		result.collect(w.history, w.mainReport())
	} else {
		result.collect(nil, w.inspector.previous[id])
	}
	if side := w.parallel.threads[id]; side != nil && side.details.ProviderID == id {
		var latest *requestReport
		if side.cancel != nil {
			latest = &requestReport{side: true, requested: side.requested, details: side.details, started: side.started, state: requestRunning}
		} else if n := len(side.history); n > 0 {
			latest = side.history[n-1].report
		}
		if latest == nil {
			latest = &requestReport{side: true, details: side.details, state: requestComplete}
		}
		result.collect(side.history, latest)
	}
	if len(result.current) > 1 && w.active().Pane == "agent" && w.active().Agent == id {
		slices.Reverse(result.current)
	}
	slices.SortStableFunc(result.older, func(a, b *requestReport) int { return b.started.Compare(a.started) })
	return result
}
func (w *workspace) browseReport(step int) {
	prior := w.reports(w.inspector.id).older
	current := slices.Index(prior, w.inspector.selected)
	next := max(-1, min(len(prior)-1, current+step))
	w.inspector.selected = nil
	if next >= 0 {
		w.inspector.selected = prior[next]
	}
	w.scroll = 0
}
func (r *providerRows) requests(reports reportList, selected *requestReport) {
	if index := slices.Index(reports.older, selected); index >= 0 {
		r.report(selected, fmt.Sprintf("Earlier %d of %d", index+1, len(reports.older)))
		return
	}
	if len(reports.current) == 0 {
		r.section("Latest request")
		r.field("Usage", "Not reported")
	}
	for _, item := range reports.current {
		r.report(item, "")
	}
}
