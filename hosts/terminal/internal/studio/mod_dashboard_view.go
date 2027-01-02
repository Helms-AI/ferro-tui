package studio

import (
	"strconv"
	"strings"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

// All positions are relative to the pane, before scrolling. A component's
// tree path stays the same when a horizontal group collapses into a stack.
type dashboardView struct {
	owner                 string
	taskTitle             string
	taskDigest            string
	counts                mod.TaskCounts
	links                 map[linkedMod]libraryRef
	collapsed             bool
	tabs                  map[string]int
	cells                 []dashboardCell
	shortcuts             []dashboardShortcut
	focused               bool
	selected              string
	height, total, scroll int
}

// Compact strips paint only one title. Keep every sibling shortcut tied
// to the strip's position so scrolling it out of view disables the keys.
type dashboardShortcut struct {
	key        rune
	strip, tab int
}

type dashboardCell struct {
	x, y, cols     int
	text, color    string
	bold           bool
	target, action string
	tab, count     int
}

func (d *dashboardView) draw(w *workspace, p painter, r rect, e *mod.Entry, focus, preview bool) {
	clear(d.links)
	d.collapsed = false
	d.cells = d.cells[:0]
	d.shortcuts = d.shortcuts[:0]
	d.focused = focus
	d.height = max(0, r.h)
	if r.w < 3 || d.height == 0 || e == nil || e.Disabled {
		return
	}
	if d.tabs == nil {
		d.tabs = make(map[string]int)
	}
	// Read the complete saved board once per revision, even when the
	// Tasks table and its status links are on different tabs.
	if !preview && (e.Digest == "" || d.taskDigest != e.Digest) {
		d.taskDigest = e.Digest
		d.counts = mod.TaskCounts{}
		for id := range e.NavigationLinks() {
			if _, ok := mod.TaskDestination(id); ok {
				d.counts = e.Manifest.TaskCounts()
				break
			}
		}
	}
	d.owner = e.ID
	d.total = d.layout(w, p, e.View, "", 0, 0, r.w-1, false, preview)
	d.taskTitle = ""
	d.scroll = min(d.scroll, max(0, d.total-d.height))
	if i := d.selection(); i >= 0 {
		d.reveal(d.cells[i])
	} else {
		d.selectVisible()
	}
	for _, cell := range d.cells {
		if !d.visible(cell) {
			continue
		}
		y := r.y + cell.y - d.scroll
		bg := p.Canvas
		if cell.target != "" && cell.target == d.selected && (cell.count == 0 || d.tabs[cell.target] == cell.tab) {
			bg = p.Surface
			p.fill(rect{r.x + cell.x, y, cell.cols, 1}, bg)
			if focus {
				p.text(r.x+cell.x, y, 1, "▌", p.Focus, bg, true)
			}
		}
		p.text(r.x+cell.x+1, y, cell.cols-1, cell.text, cell.color, bg, cell.bold)
	}
	if d.total > d.height {
		y := d.scroll * (d.height - 1) / (d.total - d.height)
		p.text(r.x+r.w-1, r.y+y, 1, "┃", p.Muted, p.Canvas, false)
	}
}

func dashboardTone(p painter, tone, fallback string) string {
	switch tone {
	case "accent":
		return p.Accent
	case "muted":
		return p.Muted
	default:
		return fallback
	}
}

func (d *dashboardView) layout(w *workspace, p painter, items []mod.Component, path string, x, y, cols int, horizontal, preview bool) int {
	wantsRow := horizontal && len(items) > 1
	across := wantsRow && cols >= 24*len(items)
	if wantsRow && !across {
		d.collapsed = true
	}
	end := y
	for index, c := range items {
		id := path + "/" + strconv.Itoa(index)
		left, size, top := x, cols, end
		if across {
			size = cols / len(items)
			left, top = x+index*size, y
		}
		row := func(text, color string, bold bool) {
			d.cells = append(d.cells, dashboardCell{x: left, y: top, cols: size, text: text, color: color, bold: bold})
			top++
		}
		mutedRows := func(text string) {
			for _, part := range wrap(text, size-1) {
				row(part, p.Muted, false)
			}
		}
		if c.Label != "" && c.Kind != "button" && c.Kind != "metric" && c.Kind != "navigate" {
			row(c.Label, dashboardTone(p, c.Tone, p.Text), true)
		}
		switch c.Kind {
		case "group":
			top = d.layout(w, p, c.Children, id, left, top, size, c.Value == "horizontal", preview)
		case "tabs":
			n := len(c.Children)
			if n == 0 {
				continue
			}
			active := min(d.tabs[id], n-1)
			d.tabs[id] = active
			d.tabStrip(p, c.Children, id, active, left, top, size)
			section := c.Children[active]
			top = d.layout(w, p, section.Children, id+"/"+strconv.Itoa(active), left, top+1, size, section.Value == "horizontal", preview)
		case "text":
			for _, line := range wrap(c.Value, size-1) {
				row(line, dashboardTone(p, c.Tone, p.Text), false)
			}
		case "metrics":
			ref, ok := mod.DashboardTarget(mod.DestinationID(c.Value))
			if !ok {
				mutedRows("Unavailable")
				break
			}
			mutedRows("Metrics · " + ref)
			if preview {
				mutedRows("Preview")
				break
			}
			source, _ := w.resolveLink(linkedMod{id: ref, dashboard: true})
			if source == nil || ref == d.owner {
				mutedRows("Unavailable")
				break
			}
			// ProjectedMetrics only emits built-in metrics. Never render
			// the referenced tree or forward its interactive elements.
			metrics := source.ProjectedMetrics()
			if len(metrics) == 0 {
				mutedRows("No metrics")
				break
			}
			top = d.layout(w, p, metrics, id, left, top, size, false, false)
		case "metric":
			b := panelBinding(c.Binding)
			fact := w.observe(b)
			label := b.title()
			if c.Label != "" && c.Label != label {
				label += " · " + c.Label
			}
			row(label, p.Text, true)
			switch {
			case fact.at.IsZero():
				row("No result", p.Muted, false)
			case fact.stale || time.Since(fact.at) >= staleAfter:
				row("Stale · "+fact.value, p.Warning, false)
			default:
				live := "Live · " + fact.value
				if (b == panelBinding(mod.MetricAgentActivity) || b == panelBinding(mod.MetricAgents)) && width(live) >= size {
					mutedRows(strings.ReplaceAll(live, " · ", "\n"))
				} else {
					row(live, p.Muted, false)
				}
			}
		case "list":
			for _, record := range c.Rows {
				if len(record) == 1 {
					row("• "+record[0], p.Text, false)
				}
			}
		case "table":
			top = d.table(p, c, left, top, size)
		case "navigate":
			label, ok := mod.DestinationLabel(mod.DestinationID(c.Value))
			if !ok {
				break
			}
			if width(label)+3 > size {
				mutedRows("Widen pane")
				break
			}
			dest := mod.DestinationID(c.Value)
			scope, taskLink := mod.TaskDestination(dest)
			labels := dashboardLinkLabels(dest, label, scope)
			action := labels.action
			if preview {
				if full := labels.preview + " · Preview"; width(full) < size {
					label = full
				}
				row(label, p.Muted, false)
				break
			}
			if target, linked := linkedDestination(mod.DestinationID(c.Value)); linked && !d.rememberLink(w, target) {
				mutedRows(label + " · Unavailable")
				break
			}
			if width("↵ "+action) < size {
				label = action
			}
			if count, available := d.counts.Count(scope); taskLink && available {
				if full := action + " · " + strconv.Itoa(count); width("↵ "+full) < size {
					label = full
				}
			}
			row("↵ "+label, p.Text, true)
			link := &d.cells[len(d.cells)-1]
			link.target, link.action = id+":"+c.Value, c.Value
		case "button":
			if c.Action != "check" && c.Action != "test" && c.Action != "build" {
				continue
			}
			cmd, ok := w.lookup(c.Action)
			if !ok {
				continue
			}
			label := cmd.Label
			if preview || !w.ready[c.Action] {
				status := "Unavailable"
				if preview {
					status = "Preview"
				}
				mutedRows(label + " · " + status)
			} else if width("↵ "+label) >= size {
				mutedRows("Widen pane")
			} else {
				if !strings.EqualFold(c.Label, label) && c.Label != "" && width(label)+width(c.Label)+6 <= size {
					label += " · " + c.Label
				}
				row("↵ "+label, p.Text, true)
				button := &d.cells[len(d.cells)-1]
				button.target, button.action = id+":"+c.Action, c.Action
			}
		}
		end = max(end, top)
	}
	return end
}

func dashboardTabWidth(section mod.Component) int {
	cells := 1 + width(section.Label)
	if section.Shortcut != "" {
		cells += 4
	}
	return max(8, cells)
}

// At narrow widths keep one readable title and wrap-around mouse targets.
func (d *dashboardView) tabStrip(p painter, sections []mod.Component, id string, active, x, y, cols int) {
	n := len(sections)
	if d.focused {
		for i, section := range sections {
			if key := section.Shortcut; len(key) == 1 && key[0] >= 'a' && key[0] <= 'z' {
				d.shortcuts = append(d.shortcuts, dashboardShortcut{key: rune(key[0]), strip: len(d.cells), tab: i})
			}
		}
	}
	// Preserve existing click targets when equal shares fit. Otherwise
	// redistribute spare cells before switching to the compact strip.
	needed, equal := 0, true
	for i, section := range sections {
		minimum := dashboardTabWidth(section)
		needed += minimum
		equal = equal && minimum <= (i+1)*cols/n-i*cols/n
	}
	compact := n > 1 && cols < needed
	tab := func(index, left, size int, arrow string) {
		cell := dashboardCell{x: x + left, y: y, cols: size, text: arrow, color: p.Muted, tab: index, count: n, target: id}
		if index == active {
			cell.color, cell.bold = p.Accent, true
		}
		if arrow == "" {
			section := sections[index]
			cell.color = dashboardTone(p, section.Tone, cell.color)
			prefix := ""
			if section.Shortcut != "" {
				prefix = "[" + section.Shortcut + "] "
			}
			if compact {
				position := strconv.Itoa(active+1) + "/" + strconv.Itoa(n) + " "
				if size >= dashboardTabWidth(section)+len(position) {
					prefix = position + prefix
				}
				if size <= len(prefix)+1 {
					prefix = ""
				}
			}
			cell.text = prefix + fit(section.Label, size-1-len(prefix))
		}
		d.cells = append(d.cells, cell)
	}
	if compact {
		edge := min(3, cols/3)
		tab((active+n-1)%n, 0, edge, "‹")
		tab(active, edge, cols-2*edge, "")
		tab((active+1)%n, cols-edge, edge, "›")
		return
	}
	start := 0
	for i, section := range sections {
		stop := (i + 1) * cols / n
		if !equal && n > 1 {
			extra := cols - needed
			stop = start + dashboardTabWidth(section) + (i+1)*extra/n - i*extra/n
		}
		tab(i, start, stop-start, "")
		start = stop
	}
}

func (d *dashboardView) visible(c dashboardCell) bool {
	return c.y >= d.scroll && c.y < d.scroll+d.height
}
func (d *dashboardView) selection() int {
	if d.selected != "" {
		for i, c := range d.cells {
			if c.target == d.selected && (c.count == 0 || d.tabs[c.target] == c.tab) {
				return i
			}
		}
	}
	return -1
}
func (d *dashboardView) selectVisible() {
	d.selected = ""
	for _, c := range d.cells {
		if c.target != "" && d.visible(c) {
			d.selected = c.target
			return
		}
	}
}
func (d *dashboardView) reveal(c dashboardCell) {
	d.scroll = max(c.y-d.height+1, min(d.scroll, c.y))
}
func (d *dashboardView) changeTab(c dashboardCell, tab int) {
	d.selected = c.target
	d.tabs[c.target] = tab
	// Do not dispatch an old tab's button before the next paint.
	d.cells = d.cells[:0]
	d.shortcuts = d.shortcuts[:0]
}

func (d *dashboardView) visibleShortcut(k *tcell.EventKey) (dashboardShortcut, bool) {
	if k.Key() == tcell.KeyRune && k.Modifiers() == tcell.ModNone {
		for _, shortcut := range d.shortcuts {
			if k.Rune() == shortcut.key && d.visible(d.cells[shortcut.strip]) {
				return shortcut, true
			}
		}
	}
	return dashboardShortcut{}, false
}

func (d *dashboardView) hasVisibleShortcut(k *tcell.EventKey) bool {
	_, ok := d.visibleShortcut(k)
	return ok
}

func (d *dashboardView) key(k *tcell.EventKey) string {
	i := d.selection()
	switch k.Key() {
	case tcell.KeyRune:
		if shortcut, ok := d.visibleShortcut(k); ok {
			d.changeTab(d.cells[shortcut.strip], shortcut.tab)
		}
		return ""
	case tcell.KeyEnter:
		if i >= 0 && d.visible(d.cells[i]) {
			return d.cells[i].action
		}
	case tcell.KeyLeft, tcell.KeyRight:
		if i >= 0 && d.cells[i].count > 0 {
			c := d.cells[i]
			step := 1
			if k.Key() == tcell.KeyLeft {
				step = -1
			}
			d.changeTab(c, (c.tab+c.count+step)%c.count)
		}
		return ""
	case tcell.KeyUp, tcell.KeyDown:
		step := 1
		if k.Key() == tcell.KeyUp {
			step = -1
		}
		first := i + step
		if i < 0 && step < 0 {
			first = len(d.cells) - 1
		}
		for j := first; j >= 0 && j < len(d.cells); j += step {
			c := d.cells[j]
			if c.target == "" || c.target == d.selected || i < 0 && !d.visible(c) {
				continue
			}
			d.selected = c.target
			d.reveal(c)
			return ""
		}
		d.scroll += step
	case tcell.KeyHome:
		d.scroll = 0
	case tcell.KeyEnd:
		d.scroll = d.total
	case tcell.KeyPgUp:
		d.scroll -= max(1, d.height-1)
	case tcell.KeyPgDn:
		d.scroll += max(1, d.height-1)
	default:
		return ""
	}
	d.scroll = max(0, min(d.scroll, d.total-d.height))
	if i < 0 || !d.visible(d.cells[i]) {
		d.selectVisible()
	}
	return ""
}

func (d *dashboardView) click(x, y int) string {
	if y < 0 || y >= d.height {
		return ""
	}
	for _, c := range d.cells {
		if c.target != "" && c.y == y+d.scroll && x >= c.x && x < c.x+c.cols {
			if c.count > 0 {
				d.changeTab(c, c.tab)
			} else {
				d.selected = c.target
			}
			return c.action
		}
	}
	return ""
}
