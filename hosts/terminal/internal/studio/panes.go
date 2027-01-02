package studio

func (w *workspace) content(p painter, r rect, kind string) []line {
	switch kind {
	case "status":
		return w.statusSnapshot().lines(p, r)
	case "review":
		return w.reviewSnapshot().lines(p, r)
	case "output":
		return w.outputSnapshot().lines(p, r)
	case "source":
		if len(w.files) == 0 {
			var rows []line
			for _, text := range wrap("Open a project containing .ferro files.", r.w-4) {
				rows = append(rows, line{text, p.Muted, false})
			}
			return rows
		}
		rows, _ := sourceLines(p, r, w.source, 0)
		return rows
	}
	return nil
}

func (w *workspace) drawTile(p painter, t tile) {
	r := t.rect
	focus := t.index == w.focus
	kind := t.pane.Pane
	t.pane.local().citations = nil
	p.fill(r, p.Canvas)
	h := title(kind)
	bound := w.binding(t.pane).active()
	if bound {
		if e := w.boundDashboard(t.pane); e != nil {
			h = e.Title
		} else if e := w.boundForm(t.pane); e != nil {
			h = e.Title
			if h == "" {
				h = e.Name
			}
		}
	} else {
		switch kind {
		case "chat":
			if w.provider().ID != "" && width(h+"    /details") <= r.w-4 {
				h += "    /details"
			}
		case "mod":
			h = w.modTitle(t.pane.Mod)
		case "agent":
			h = w.parallelTitle(t.pane.Agent, r.w-4)
		case "source":
			h = w.sourceTitle(t.pane.local())
		case "output":
			h = w.outputSnapshot().title()
		case "panel":
			h = t.pane.Title
		}
	}
	header := rect{r.x, r.y, r.w, 1}
	p.fill(header, p.Rail)
	fg := p.Muted
	if focus {
		fg = p.Text
		p.text(r.x, r.y, 1, "▌", p.Focus, p.Rail, true)
	}
	p.line(header, 0, h, fg, p.Rail, true)
	r.y += 2
	r.h -= 2
	if bound {
		w.drawBound(p, r, t.pane, focus)
		return
	}
	if c, ok := contribution(kind); ok {
		c.draw(w, p, r, t.pane, focus)
		return
	}
	if kind == "mod" {
		w.drawModForm(p, r, t.pane, focus)
	}
}
