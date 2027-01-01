package studio

import (
	"fmt"
	"path/filepath"
)

type filesSnapshot struct {
	rows     []option
	selected int
}

func (w *workspace) paintFiles(p painter, r rect, _ *node, focus bool) {
	s := filesSnapshot{rows: make([]option, len(w.files)), selected: w.file}
	for i, name := range w.files {
		s.rows[i].label = name
	}
	s.draw(p, r, focus)
}

func (s filesSnapshot) draw(p painter, r rect, focus bool) {
	if len(s.rows) == 0 {
		p.line(r, 0, "No Ferro files", p.Muted, p.Canvas, false)
		return
	}
	p.list(r, s.rows, s.selected, focus)
}

type statusTool struct {
	program string
	ready   bool
}

type statusSnapshot struct {
	project, provider string
	files, ready      int
	tools             []statusTool
}

func (w *workspace) statusSnapshot() statusSnapshot {
	s := statusSnapshot{project: filepath.Base(w.dir), provider: w.agentName(), files: len(w.files)}
	if id := w.provider().ID; id != "" && w.prefs.Models[id] != "" {
		s.provider += "  ·  " + w.configuredModel(id)
	}
	seen := map[string]bool{}
	for _, c := range w.commands {
		if c.Risk == "private" || c.Risk == "mod" || seen[c.Program] {
			continue
		}
		seen[c.Program] = true
		s.tools = append(s.tools, statusTool{c.Program, w.ready[c.ID]})
		if w.ready[c.ID] {
			s.ready++
		}
	}
	return s
}

func (s statusSnapshot) lines(p painter, r rect) []line {
	rows := []line{
		{s.project, p.Text, true},
		{fmt.Sprintf("%d Ferro files", s.files), p.Muted, false}, {},
		{"Assistant", p.Text, true}, {s.provider, p.Muted, false}, {},
		{fmt.Sprintf("Tools  %d / %d", s.ready, len(s.tools)), p.Text, true},
	}
	if r.h >= len(rows)+len(s.tools) {
		for _, tool := range s.tools {
			mark, fg := "– ", p.Quiet
			if tool.ready {
				mark, fg = "✓ ", p.Muted
			}
			rows = append(rows, line{mark + tool.program, fg, false})
		}
	}
	if s.ready < len(s.tools) {
		rows = append(rows, line{}, line{"Run ferro-tui setup", p.Warning, false})
	}
	return rows
}

func (w *workspace) paintStatus(p painter, r rect, n *node, _ bool) {
	state := n.local()
	state.scroll = p.lines(r, w.statusSnapshot().lines(p, r), state.scroll, false)
}

func (w *workspace) paintSource(p painter, r rect, n *node, _ bool) {
	w.drawSource(p, r, n.local())
}
