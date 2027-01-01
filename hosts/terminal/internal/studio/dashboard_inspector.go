package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const dashboardInspector = "Dashboard outline"

type dashboardInspection struct {
	back     string
	source   libraryRef
	provider agent.Provider
	removals []string
	parts    []mod.DashboardItem
	selected int
	page     int
}

func (w *workspace) inspectDashboard(e mod.Entry) {
	parts, err := mod.DashboardItems(e.Manifest)
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.mods.path = e.Path
	w.mods.inspection = dashboardInspection{
		back: w.menu, source: libraryRef{e.Name, e.ID, e.Path, e.Digest}, provider: w.provider(),
		parts: parts, removals: outlineRemovals(parts),
	}
	w.menuAt(dashboardInspector)
}

func (w *workspace) drawDashboardInspector(p painter, r rect) {
	e := w.selectedMod()
	info := w.mods.inspection
	if !info.source.matches(e) || info.provider != w.provider() || !canRevise(*e) || !e.Supports(w.provider().ID) {
		p.line(r, 0, "Dashboard changed · reopen", p.Warning, p.Canvas, true)
		return
	}
	p.line(r, 0, dashboardInspector, p.Text, p.Canvas, true)
	var rows []line
	add := func(depth int, text, color string, bold bool) {
		indent := strings.Repeat(" ", min(depth*2, max(0, r.w-16)))
		for _, part := range wrap(clean(text), max(1, r.w-width(indent)-4)) {
			rows = append(rows, line{indent + part, color, bold})
		}
	}
	add(0, e.Name, p.Text, true)
	if e.ChatEnabled {
		add(0, "Enabled in Chat", p.Muted, false)
	}
	rows = append(rows, line{})
	start, end := 0, 0
	for i, part := range info.parts {
		title := part.Label
		if part.Detail != "" {
			title += " · " + part.Detail
		}
		if i != info.selected {
			add(part.Depth, title, p.Text, false)
			continue
		}
		start = len(rows)
		add(part.Depth, "▌ "+title, p.Focus, true)
		if hint := w.outlineHint(e.ID, part); hint != "" {
			add(part.Depth+1, hint, p.Muted, false)
		}
		end = len(rows)
	}
	height := max(1, r.h-1)
	w.mods.inspection.page = max(1, height-3)
	if info.selected == 0 && end <= height {
		w.scroll = 0
	}
	w.scroll = min(start, max(w.scroll, end-height))
	w.scroll = p.lines(rect{r.x, r.y + 1, r.w, height}, rows, w.scroll, false)
}
