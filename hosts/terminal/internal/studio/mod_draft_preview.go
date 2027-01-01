package studio

import (
	"maps"
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

// The draft has its own input buffers. No provider or catalog is consulted.
type draftPreview struct {
	fieldExample   string
	sectionExample string
	editExample    string
	dashboard      dashboardView
	entry          mod.Entry
	form           *modForm
	choiceEdits    map[string]uint64
	height, scroll int
}

func (v *draftPreview) update(m mod.Manifest) {
	if m.SchemaVersion == 2 && mod.Validate(m) == nil {
		*v = draftPreview{entry: mod.Entry{Manifest: m}, dashboard: v.revisedDashboard(m), editExample: dashboardEditHint(m)}
		return
	}
	if mod.Validate(m) != nil || slices.ContainsFunc(m.Commands, func(c mod.Command) bool { return c.Action != "render" }) {
		*v = draftPreview{}
		return
	}
	if v.entry.ID != m.ID {
		v.form = nil
		v.choiceEdits = nil
	}
	e := mod.Entry{Manifest: m}
	*v = draftPreview{entry: e, fieldExample: formEditExample(m), form: reconcileModInputs(e, v.form), choiceEdits: v.choiceEdits}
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
		var id, before string
		if i := v.form.chosen; i < len(v.entry.Fields) && v.entry.Fields[i].Kind == "select" {
			id = v.entry.Fields[i].ID
			before = v.form.fields[id].text()
		}
		v.form.editKey(&v.entry, k)
		if id != "" && v.form.fields[id].text() != before {
			if v.choiceEdits == nil {
				v.choiceEdits = make(map[string]uint64)
			}
			v.choiceEdits[id]++
		}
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
		display := draftCues(v.entry.Fields, fields)
		inv, err := v.entry.PreviewTemplate(display)
		// Repeated blank slots can overflow the output limit with cues alone.
		if err != nil && !maps.Equal(display, fields) {
			inv, err = v.entry.PreviewTemplate(fields)
		}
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
	if question := v.entry.ReviewQuestion; question != "" && body.w >= 6 && body.h > 0 {
		// The question is separate local text, never part of the rendered brief.
		flow := textFlow{cols: body.w - 4}
		flow.write("", "", spans{{"Agent question", strong}})
		flow.plain(question)
		flow.blank()
		flow.rows = append(flow.rows, renderResponse(f.result, flow.cols)...)
		v.scroll = p.formatted(body, flow.rows, v.scroll)
		return
	}
	v.scroll = p.markdown(body, f.result, v.scroll)
}

type redoAnswer struct {
	value      string
	choiceEdit uint64
}

// Undo can remove one option while leaving its field in place. Track
// explicit edits separately from the fallback selected by reconciliation.
func (v *draftPreview) removedAnswers(previous mod.Manifest) map[string]redoAnswer {
	if v.form == nil {
		return nil
	}
	var removed map[string]redoAnswer
	for _, f := range v.entry.Fields {
		answer := v.form.fields[f.ID].text()
		if answer == "" || slices.ContainsFunc(previous.Fields, func(other mod.Field) bool {
			return other.ID == f.ID && other.Kind == f.Kind &&
				(f.Kind != "select" || slices.Contains(other.Options, answer))
		}) {
			continue
		}
		if removed == nil {
			removed = make(map[string]redoAnswer)
		}
		removed[f.ID] = redoAnswer{value: answer, choiceEdit: v.choiceEdits[f.ID]}
	}
	return removed
}

func (v *draftPreview) restoreAnswers(answers map[string]redoAnswer) {
	if v.form == nil {
		return
	}
	for id, answer := range answers {
		if buf := v.form.fields[id]; buf != nil && (v.form.kinds[id] != "select" || answer.choiceEdit == v.choiceEdits[id]) {
			buf.set(answer.value)
		}
	}
}

// Test suggestions against an independent draft once per revision. A form
// can run out of template space before reaching the field count limit.
func formEditExample(m mod.Manifest) string {
	var probe mod.Draft
	if len(m.Fields) >= mod.FormCapabilities().MaxFields || probe.Push(m) != nil {
		return ""
	}
	for _, name := range []string{"Owner", "Deadline", "Notes", "Team"} {
		if probe.AddTextField(name) == nil {
			return "Try “Add a text field called " + name + "”"
		}
	}
	return ""
}
