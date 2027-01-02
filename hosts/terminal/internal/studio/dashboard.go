package studio

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type panelBinding string

const (
	fileCount  panelBinding = panelBinding(mod.MetricFiles)
	toolCount  panelBinding = panelBinding(mod.MetricTools)
	lastCheck  panelBinding = panelBinding(mod.MetricCheck)
	lastBuild  panelBinding = panelBinding(mod.MetricBuild)
	lastTest   panelBinding = panelBinding(mod.MetricTest)
	staleAfter              = 5 * time.Minute
)

func (b panelBinding) title() string {
	metric, _ := mod.LookupMetric(mod.MetricID(b))
	return metric.Title
}

type observation struct {
	value string
	stale bool
	at    time.Time
}

// Read only local aggregates, the last scan or a public run outcome. No paths, logs,
// prompts or private tools are available through a binding.
func (w *workspace) observe(b panelBinding) observation {
	switch b {
	case panelBinding(mod.MetricModsReady), panelBinding(mod.MetricModsPaused), panelBinding(mod.MetricModsDisabled):
		if !w.mods.scanned {
			return observation{}
		}
		index := w.mods.catalogIndex()
		count := index.readyCount
		switch b {
		case panelBinding(mod.MetricModsPaused):
			count = index.pausedCount
		case panelBinding(mod.MetricModsDisabled):
			count = index.disabledCount
		}
		return observation{value: strconv.Itoa(count), at: time.Now(), stale: w.mods.issue != ""}
	case panelBinding(mod.MetricAgentActivity):
		return observation{value: w.requestCounts().activityLabel(), at: time.Now()}
	case panelBinding(mod.MetricAgents):
		return observation{value: w.requestCounts().label(), at: time.Now()}
	case panelBinding(mod.MetricOperation):
		return observation{value: w.gitOperation, at: w.scanned}
	case panelBinding(mod.MetricBranch):
		return observation{value: w.branchName, at: w.scanned}
	case fileCount:
		count := fmt.Sprintf("%d files", len(w.files))
		if len(w.files) == 1 {
			count = "1 file"
		}
		if len(w.files) == 2000 {
			count = "2,000+ files"
		}
		return observation{value: count, at: w.scanned}
	case toolCount:
		ready := 0
		seen := make(map[string]bool)
		for _, c := range spec.Actions {
			if !seen[c.Program] && w.ready[c.ID] {
				ready++
			}
			seen[c.Program] = true
		}
		return observation{value: fmt.Sprintf("%d/%d ready", ready, len(seen)), at: w.scanned}
	case lastCheck, lastBuild, lastTest:
		if fact, ok := w.runs.facts[strings.TrimPrefix(string(b), "run.")]; ok {
			return observation{value: fact.outcome, at: fact.at, stale: fact.revision < w.runs.revision}
		}
	}
	return observation{}
}

func (w *workspace) hasDashboard() bool {
	if w.menu == builderMenu {
		return w.mods.builder.preview.entry.SchemaVersion == 2
	}
	if w.layoutReview() {
		return true
	}
	if w.menu != "" || w.confirm != nil {
		return false
	}
	for _, t := range w.frame.panes {
		if w.boundDashboard(t.pane) != nil || w.dashboardEntry(t.pane) != nil {
			return true
		}
		for _, it := range t.pane.Items {
			if it.Binding != "" {
				return true
			}
		}
	}
	return false
}

// Keep action-only panels compact. Mixed panels reserve a second line for
// attribution and observations. Pointer selection uses this same row height.
func panelRowHeight(n *node) int {
	for _, it := range n.Items {
		if it.Action == "" {
			return 2
		}
	}
	return 1
}

func (w *workspace) selectPanel(n *node, row, height int) {
	step := panelRowHeight(n)
	room := height / step
	st := n.local()
	i := rangeStart(len(n.Items), st.selection, room) + row/step
	if row >= 0 && row/step < room && i < len(n.Items) {
		st.selection = i
	}
}

func (w *workspace) drawPanel(p painter, r rect, n *node, focus bool) {
	preview := w.menu == "Review"
	selection := min(n.local().selection, len(n.Items)-1)
	if panelRowHeight(n) == 1 {
		rows := make([]option, len(n.Items))
		for i, it := range n.Items {
			c, _ := w.lookup(it.Action)
			label, detail := it.Label, c.Label+" ↵"
			if strings.EqualFold(strings.TrimSpace(label), c.Label) {
				detail = "↵"
			}
			if preview {
				label, detail = c.Label, it.Label
				if strings.EqualFold(label, detail) {
					detail = ""
				}
			}
			rows[i] = option{label: label, detail: detail}
		}
		p.list(r, rows, selection, focus)
		return
	}
	room := r.h / 2
	start := rangeStart(len(n.Items), selection, room)
	now := time.Now()
	for j := 0; j < room && start+j < len(n.Items); j++ {
		index := start + j
		it := n.Items[index]
		row := rect{r.x, r.y + j*2, r.w, 2}
		bg := p.Canvas
		if index == selection {
			bg = p.Surface
			p.fill(row, bg)
			if focus {
				p.text(row.x, row.y, 1, "▌", p.Focus, bg, true)
			}
		}
		label, value, stamp, color := it.Label, it.Value, "", p.Muted
		switch {
		case it.Action != "":
			c, _ := w.lookup(it.Action)
			value = c.Label
			if strings.EqualFold(strings.TrimSpace(label), value) {
				value = "Action"
			}
			if !w.ready[c.ID] {
				label, value = c.Label, "Unavailable"
			} else if preview {
				label, value = c.Label, "Action"
			} else {
				value = "↵ " + value
			}
		case it.Binding != "":
			label = it.Binding.title()
			fact := w.observe(it.Binding)
			value = "No result"
			if !fact.at.IsZero() {
				stamp = fact.at.Local().Format("15:04")
				value = "Live · " + fact.value
				if fact.stale || now.Sub(fact.at) >= staleAfter {
					value = "Stale · " + fact.value
					color = p.Warning
				}
			}
		default:
			if value == "" {
				label, value = "AI note", it.Label
			} else {
				label = "AI note · " + it.Label
			}
		}
		p.text(row.x+2, row.y, row.w-5-width(stamp), label, p.Text, bg, index == selection)
		p.text(row.x+row.w-2-width(stamp), row.y, width(stamp), stamp, p.Muted, bg, false)
		p.line(row, 1, value, color, bg, false)
	}
	if len(n.Items) > room {
		y := start * (r.h - 1) / (len(n.Items) - room)
		p.text(r.x+r.w-1, r.y+y, 1, "┃", p.Muted, p.Canvas, false)
	}
}
