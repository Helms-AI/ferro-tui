package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

// The draft has its own input buffers. No provider or catalog is consulted.
type draftPreview struct {
	sectionExample string
	dashboard      dashboardView
	entry          mod.Entry
	form           *modForm
	height, scroll int
}

func (v *draftPreview) update(m mod.Manifest) {
	if m.SchemaVersion == 2 && mod.Validate(m) == nil {
		*v = draftPreview{entry: mod.Entry{Manifest: m}, dashboard: v.revisedDashboard(m)}
		return
	}
	if mod.Validate(m) != nil || slices.ContainsFunc(m.Commands, func(c mod.Command) bool { return c.Action != "render" }) {
		*v = draftPreview{}
		return
	}
	if v.entry.ID != m.ID {
		v.form = nil
	}
	e := mod.Entry{Manifest: m}
	*v = draftPreview{entry: e, form: reconcileModInputs(e, v.form)}
	// Every button in a draft refreshes the same local template.
	v.form.reselect = false
}

func (v *draftPreview) key(k *tcell.EventKey) {
	if v.entry.SchemaVersion == 2 {
		if len(v.dashboard.cells) != 0 {
			v.dashboard.key(k)
		}
		return
	}
	if v.form == nil {
		return
	}
	switch k.Key() {
	case tcell.KeyPgDn, tcell.KeyPgUp:
		_, count := formRows(&v.entry, v.form, v.height)
		step := max(1, v.height-count-1)
		if k.Key() == tcell.KeyPgUp {
			step = -step
		}
		v.scroll = max(0, v.scroll+step)
	case tcell.KeyEnter:
		v.scroll = 0
	default:
		v.form.editKey(&v.entry, k)
	}
}

func (v *draftPreview) click(row int) {
	if v.form == nil || row < 0 || row >= v.height {
		return
	}
	start, count := formRows(&v.entry, v.form, v.height)
	if row >= count {
		return
	}
	v.form.chosen = start + row
	v.form.chooseCommand(&v.entry)
	if v.form.chosen >= len(v.entry.Fields) {
		v.scroll = 0
	} else if v.textField() == nil {
		v.key(tcell.NewEventKey(tcell.KeyRight, 0, 0))
	}
}

func (v *draftPreview) textField() *editor {
	if v.form == nil || v.form.chosen >= len(v.entry.Fields) {
		return nil
	}
	field := v.entry.Fields[v.form.chosen]
	if field.Kind != "text" {
		return nil
	}
	return v.form.fields[field.ID]
}

func (v *draftPreview) draw(p painter, r rect, focus bool) {
	v.height = r.h
	f := v.form
	if f == nil || r.h < 1 || r.w < 1 {
		return
	}
	body := f.drawControls(p, r, &v.entry, focus)
	if f.provenance == nil || f.inputsChanged() {
		fields := f.values()
		inv, err := v.entry.PreviewTemplate(fields)
		if err != nil {
			message := err.Error()
			if field, ok := err.(*mod.InputError); ok {
				message = field.Hint
			}
			p.line(body, 0, message, p.Warning, p.Canvas, false)
			return
		}
		f.setTemplate(f.primary.ID, inv.Template, fields)
		v.scroll = 0
	}
	v.scroll = p.markdown(body, f.result, v.scroll)
}

// Keep only disappearing text answers on the matching redo step. Answers
// for fields that remain visible may still be edited after Undo.
func (v *draftPreview) removedAnswers(previous mod.Manifest) map[string]string {
	if v.form == nil {
		return nil
	}
	var removed map[string]string
	for _, f := range v.entry.Fields {
		if f.Kind != "text" || slices.ContainsFunc(previous.Fields, func(other mod.Field) bool { return other.ID == f.ID && other.Kind == f.Kind }) {
			continue
		}
		if answer := v.form.fields[f.ID].text(); answer != "" {
			if removed == nil {
				removed = make(map[string]string)
			}
			removed[f.ID] = answer
		}
	}
	return removed
}
func (v *draftPreview) restoreAnswers(answers map[string]string) {
	if v.form == nil {
		return
	}
	for id, value := range answers {
		if v.form.kinds[id] == "text" {
			v.form.fields[id].set(value)
		}
	}
}
