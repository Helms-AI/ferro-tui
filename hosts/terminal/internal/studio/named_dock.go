package studio

import (
	"regexp"
	"strings"
)

var namedDockPhrase = regexp.MustCompile(`(?i)^(?:please +)?move +(?:the +)?chat +(?:pane +)?(?:(?:to +the +)?(left|right) +of|(above|below|underneath)) +(?:the +)?(project|tools|output|diagnostics|source|status|review)(?: +pane)?\.?$`)

type dockTarget struct {
	node    *node
	kind    string
	binding paneBinding
}

func (w *workspace) visibleDockTarget(kind string) (dockTarget, int, string) {
	var target dockTarget
	index := -1
	for _, t := range w.layout.tiles(w.frame.area, w.focus) {
		if t.pane.Pane != kind {
			continue
		}
		if index >= 0 {
			return dockTarget{}, -1, "Multiple matching panes · Use the Layout menu"
		}
		binding := w.binding(t.pane)
		if binding.Disabled {
			continue
		}
		target = dockTarget{t.pane, kind, binding}
		index = t.index
	}
	if index < 0 {
		return dockTarget{}, -1, "Show the target pane first"
	}
	return target, index, ""
}

func (w *workspace) namedChatDock(text string) bool {
	m := namedDockPhrase.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return false
	}
	if w.active().Pane != "chat" || w.menu != "" || w.confirm != nil || w.pointer.dock != nil || w.zoom || w.frame.area.w <= 0 {
		w.notice = "Show Chat and the target pane first"
		return true
	}
	side, kind := strings.ToLower(m[1]+m[2]), strings.ToLower(m[3])
	if side == "underneath" {
		side = "below"
	}
	switch kind {
	case "project":
		kind = "files"
	case "diagnostics":
		kind = "output"
	}
	target, to, problem := w.visibleDockTarget(kind)
	if problem != "" {
		w.notice = problem
		return true
	}
	d := &dockIntent{source: w.active(), from: w.focus, to: to, side: side, keyboard: true, request: w.draft.text(), target: target}
	if plan := d.plan(w); plan.blocked != "" {
		w.notice = plan.blocked
		return true
	}
	w.pointer.dock = d
	return true
}
