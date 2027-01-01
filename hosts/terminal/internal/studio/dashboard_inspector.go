package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const dashboardInspector = "Dashboard outline"

type dashboardInspection struct {
	back, digest string
	parts        []mod.DashboardPart
}

func (w *workspace) inspectDashboard(e mod.Entry) {
	parts, err := mod.DashboardOutline(e.Manifest)
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.mods.path = e.Path
	w.mods.inspection = dashboardInspection{back: w.menu, digest: e.Digest, parts: parts}
	w.menuAt(dashboardInspector)
}

func (w *workspace) drawDashboardInspector(p painter, r rect) {
	e := w.selectedMod()
	info := w.mods.inspection
	if e == nil || e.Digest != info.digest || !canRevise(*e) || !e.Supports(w.provider().ID) {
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
	for _, part := range info.parts {
		title := part.Label
		if part.Detail != "" {
			title += " · " + part.Detail
		}
		add(part.Depth, title, p.Text, false)
	}
	w.scroll = p.lines(rect{r.x, r.y + 1, r.w, r.h - 1}, rows, w.scroll, false)
}
