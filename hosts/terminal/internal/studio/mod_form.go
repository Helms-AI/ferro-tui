package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"slices"
	"strings"
)

func (w *workspace) modContext(id string) contextItem {
	e, f := w.modNamed(id), w.mods.forms[id]
	if e == nil || !e.Supports(w.provider().ID) || f == nil {
		return contextItem{}
	}
	f.refreshTemplate(e)
	if f.staleResult(w.runs.revision) != "" || f.result == "" {
		return contextItem{}
	}
	return contextItem{e.Name, f.result}
}
func (f *modForm) values() map[string]string {
	v := make(map[string]string, len(f.fields))
	for id, buf := range f.fields {
		v[id] = buf.text()
	}
	return v
}
func (w *workspace) reconcileForm(e mod.Entry) {
	if w.mods.forms == nil {
		w.mods.forms = make(map[string]*modForm)
	}
	prev := w.mods.forms[e.ID]
	if prev != nil && prev.path != e.Path {
		prev = nil
	}
	f := reconcileModInputs(e, prev)
	if prev != nil {
		if id := prev.renderID; id != "" && slices.ContainsFunc(e.Commands, func(c mod.Command) bool { return c.ID == id && c.Action == "render" }) {
			if v, err := e.Invoke(w.provider().ID, id, f.values()); err == nil {
				f.setTemplate(id, v.Template, f.values())
			}
		}
	}
	w.mods.forms[e.ID] = f
}

func reconcileModInputs(e mod.Entry, prev *modForm) *modForm {
	f := &modForm{path: e.Path, fields: make(map[string]*editor), kinds: make(map[string]string)}
	for _, field := range e.Fields {
		f.order = append(f.order, "field."+field.ID)
		buf := new(editor)
		buf.set(field.Initial())
		if prev != nil && prev.kinds[field.ID] == field.Kind {
			old := prev.fields[field.ID]
			if field.Kind != "select" || slices.Contains(field.Options, old.text()) {
				buf = old
			}
		}
		f.fields[field.ID] = buf
		f.kinds[field.ID] = field.Kind
	}
	for _, c := range e.Commands {
		f.order = append(f.order, "action."+c.ID)
	}
	f.primary = e.Commands[0]
	if prev != nil {
		i := slices.Index(f.order, prev.order[prev.chosen])
		f.chosen = max(0, i)
		f.reselect = i < 0 || prev.reselect
		// A field submission follows the same command across reordering.
		j := slices.IndexFunc(e.Commands, func(c mod.Command) bool {
			old := prev.primary
			return c.ID == old.ID && c.Action == old.Action && c.Program == old.Program &&
				c.SHA256 == old.SHA256 && slices.Equal(c.Args, old.Args)
		})
		if j < 0 {
			f.reselect = true
		} else {
			f.primary = e.Commands[j]
		}
	}
	return f
}

func (n *node) addMod(id string) *node {
	n.divide("row", "mod")
	n.B.Mod = id
	return n.B
}

func (w *workspace) openMod(id string) {
	e := w.modNamed(id)
	if e == nil || e.Disabled || e.Problem != "" {
		w.notice = "Mod unavailable · F9 for details"
		return
	}
	w.menuAt("")
	if w.mods.forms[id] == nil {
		w.reconcileForm(*e)
	}
	for i, n := range w.layout.leaves() {
		if n.Mod == id {
			w.focus = i
			return
		}
	}
	old := w.layout.clone()
	w.active().addMod(id)
	if err := w.layout.validate(0); err != nil {
		w.layout = old
		w.notice = "Close a pane first"
		return
	}
	if w.name != "" {
		w.prefs.Layouts[w.name] = old
		w.name = ""
	}
	w.focus++
	w.zoom = false
}

func (w *workspace) modTextField() *editor {
	id := w.active().Mod
	e, f := w.modNamed(id), w.mods.forms[id]
	if e != nil && !e.Disabled && f != nil && f.chosen < len(e.Fields) && e.Fields[f.chosen].Kind == "text" {
		return f.fields[e.Fields[f.chosen].ID]
	}
	return nil
}
func (w *workspace) modKey(k *tcell.EventKey) {
	id := w.active().Mod
	e, f := w.modNamed(id), w.mods.forms[id]
	if e == nil || e.Disabled || f == nil {
		w.notice = "F9 to manage Mods"
		return
	}
	if e.SchemaVersion == 2 {
		if !e.Supports(w.provider().ID) {
			w.notice = "Mod paused · F9 for details"
			return
		}
		n := w.active()
		view := n.dashboardFor(e)
		state := n.local().dashboard
		switch k.Key() {
		case tcell.KeyEnter:
			if state.reselect || f.reselect {
				w.notice = "Mod changed · Choose an action with ↑ ↓"
				return
			}
		case tcell.KeyUp, tcell.KeyDown, tcell.KeyLeft, tcell.KeyRight:
			state.reselect, f.reselect = false, false
		}
		w.dashboardAction(e, view.key(k))
		return
	}
	if f.reselect && k.Key() == tcell.KeyEnter {
		w.notice = "Mod changed · Choose an action with ↑ ↓"
		return
	}
	if k.Key() != tcell.KeyEnter {
		f.editKey(e, k)
		return
	}
	if !e.Supports(w.provider().ID) {
		w.notice = "Mod paused · F9 for details"
		return
	}
	action := f.primary
	v, err := e.Invoke(w.provider().ID, action.ID, f.values())
	if err != nil {
		w.notice = err.Error()
		return
	}
	if v.Action == "render" {
		w.renderMod(f, action.ID, v)
		return
	}
	w.runMod(*e, action.ID, v, f.values())
}

func (f *modForm) editKey(e *mod.Entry, k *tcell.EventKey) {
	switch k.Key() {
	case tcell.KeyDown:
		f.chosen = min(len(e.Fields)+len(e.Commands)-1, f.chosen+1)
	case tcell.KeyUp:
		f.chosen = max(0, f.chosen-1)
	default:
		if f.chosen >= len(e.Fields) {
			return
		}
		editModField(e.Fields[f.chosen], f.fields[e.Fields[f.chosen].ID], k)
		return
	}
	f.chooseCommand(e)
}

func (f *modForm) chooseCommand(e *mod.Entry) {
	if f.chosen >= len(e.Fields) {
		f.primary = e.Commands[f.chosen-len(e.Fields)]
		f.reselect = false
	}
}

func (w *workspace) renderMod(f *modForm, id string, v mod.Invocation) {
	f.setTemplate(id, v.Template, f.values())
	w.active().local().scroll = 0
}

func editModField(field mod.Field, buf *editor, k *tcell.EventKey) {
	if field.Kind == "text" {
		buf.edit(k)
		return
	}
	d := 1
	switch {
	case k.Key() == tcell.KeyLeft:
		d = -1
	case k.Key() == tcell.KeyRight || k.Key() == tcell.KeyRune && k.Rune() == ' ':
	default:
		return
	}
	if field.Kind == "toggle" {
		if buf.text() == "true" {
			buf.set("false")
		} else {
			buf.set("true")
		}
	} else {
		opts := field.Options
		buf.set(opts[(slices.Index(opts, buf.text())+d+len(opts))%len(opts)])
	}
}
func (w *workspace) modTitle(id string) string {
	if e := w.modNamed(id); e != nil {
		if e.Title != "" {
			return e.Title
		}
		return e.Name
	}
	return "Mod · " + id
}
func formRows(e *mod.Entry, f *modForm, height int) (int, int) {
	room := min(len(e.Fields)+len(e.Commands), max(1, height-3))
	return rangeStart(len(e.Fields)+len(e.Commands), f.chosen, room), room
}
func (w *workspace) clickMod(t tile, row int) {
	id := t.pane.Mod
	e, f := w.modNamed(id), w.mods.forms[id]
	if e == nil || e.Disabled || f == nil {
		return
	}
	start, count := formRows(e, f, t.h-2)
	if row >= count {
		return
	}
	f.chosen = start + row
	f.chooseCommand(e)
	if f.chosen >= len(e.Fields) {
		w.modKey(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	} else if e.Fields[f.chosen].Kind != "text" {
		w.modKey(tcell.NewEventKey(tcell.KeyRight, 0, 0))
	}
}
func (w *workspace) drawModForm(p painter, r rect, n *node, focus bool) {
	e, f := w.modNamed(n.Mod), w.mods.forms[n.Mod]
	if e == nil || e.Disabled || f == nil {
		p.line(r, 0, "Unavailable · F9 to manage", p.Muted, p.Canvas, false)
		return
	}
	if e.SchemaVersion == 2 {
		if !e.Supports(w.provider().ID) {
			p.line(r, 0, "Paused · F9 for details", p.Warning, p.Canvas, true)
			if e.Path == f.path && mod.Validate(e.Manifest) == nil {
				v := n.dashboardFor(e)
				n.local().dashboard.reselect = true
				v.draw(w, p, rect{r.x, r.y + 1, r.w, r.h - 1}, e, false, true)
			}
			return
		}
		n.dashboardFor(e).draw(w, p, r, e, focus, false)
		return
	}
	body := f.drawControls(p, r, e, focus)
	if !e.Supports(w.provider().ID) {
		msg := e.Problem
		if msg == "" {
			msg = "Provider unavailable · F9 to rescan"
		}
		for i, txt := range wrap(msg, r.w-4) {
			p.line(body, i, txt, p.Warning, p.Canvas, false)
		}
		return
	}
	f.refreshTemplate(e)
	if msg := f.staleResult(w.runs.revision); msg != "" {
		for i, txt := range wrap(msg, r.w-4) {
			p.line(body, i, txt, p.Warning, p.Canvas, false)
		}
	} else if strings.TrimSpace(f.result) != "" {
		n.local().scroll = p.markdown(body, f.result, n.local().scroll)
	} else {
		p.line(body, 0, w.agentName()+" · Enter to run", p.Muted, p.Canvas, false)
	}
}

func (f *modForm) drawControls(p painter, r rect, e *mod.Entry, focus bool) rect {
	start, count := formRows(e, f, r.h)
	for row := range count {
		i := start + row
		selected := i == f.chosen
		cell := rect{r.x, r.y + row, r.w, 1}
		bg := p.Canvas
		if selected {
			bg = p.Surface
			p.fill(cell, bg)
		}
		if i >= len(e.Fields) {
			c := e.Commands[i-len(e.Fields)]
			name := c.Label
			if len(e.Commands) == 1 && e.Submit != "" {
				name = e.Submit
			}
			p.line(cell, 0, "› "+name, p.Text, bg, selected)
		} else {
			field := e.Fields[i]
			v := f.fields[field.ID]
			label := fit(field.Label, r.w/2)
			if selected && field.Kind == "text" {
				p.entry(cell, label, *v, "", focus)
			} else {
				value := v.text()
				if field.Kind == "toggle" {
					value = "Off"
					if v.text() == "true" {
						value = "On"
					}
				}
				if field.Kind == "select" {
					value += " ⌄"
				}
				p.line(cell, 0, label, p.Text, bg, selected)
				x := r.x + width(label) + 3
				room := r.x + r.w - 2 - x
				p.text(x, cell.y, room, fit(value, room), p.Muted, bg, false)
			}
		}
		if selected && focus {
			p.text(r.x, cell.y, 1, "▌", p.Focus, bg, true)
		}
	}
	if count < len(e.Fields)+len(e.Commands) {
		p.text(r.x+r.w-1, r.y+f.chosen-start, 1, "┃", p.Muted, p.Canvas, false)
	}
	if f.reselect {
		p.line(r, count, "↑ ↓ Choose an action", p.Warning, p.Canvas, true)
	} else if len(e.Commands) > 1 && f.chosen < len(e.Fields) {
		p.line(r, count, "Enter · "+f.primary.Label, p.Muted, p.Canvas, false)
	}
	return rect{r.x, r.y + count + 1, r.w, r.h - count - 1}
}
