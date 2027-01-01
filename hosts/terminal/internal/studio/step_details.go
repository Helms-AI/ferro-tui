package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const workflowDetailMenu = "Workflow details"
const stepDetailMenu = "Workflow step details"

type workflowInspection struct {
	ref     libraryRef
	fields  []string
	problem string
	reuse   bool
}

func (w *workspace) inspectWorkflowDetails() {
	rows := w.libraryResults()
	i := w.choice
	if i < 0 || i >= len(rows) {
		return
	}
	search := &w.mods.librarySearch
	if search.query != "" {
		i = search.indices[i]
	}
	ref := w.mods.library[i]
	source, err := w.starterFrom(ref, "")
	if err != nil {
		w.notice = err.Error()
		return
	}
	if w.menu == workflowLibrary {
		w.mods.workflowDetail = &workflowInspection{ref: ref, fields: formReviewDetails(source)}
		w.menu, w.scroll, w.notice = workflowDetailMenu, 0, ""
		return
	}
	current, ok := w.mods.builder.history.Current()
	if !ok {
		return
	}
	var trial mod.Draft
	if err := trial.Push(current); err != nil {
		w.notice = err.Error()
		return
	}
	info := &workflowInspection{ref: ref, fields: formReviewDetails(source)[len(source.Commands) : len(source.Commands)+len(source.Fields)]}
	if err := trial.AppendWorkflowStep(source); err != nil {
		info.problem = err.Error()
		if trial.AppendSharedWorkflowStep(source) == nil {
			info.reuse = true
			for i, field := range source.Fields {
				action := "Add"
				for _, existing := range current.Fields {
					if existing.ID == field.ID {
						action = "Reuse"
						break
					}
				}
				info.fields[i] = action + " · " + info.fields[i]
			}
		}
	}
	// Keep the frozen picker, including its selection and validation callback.
	w.mods.workflowDetail = info
	w.menu, w.scroll, w.notice = stepDetailMenu, 0, ""
}

func (w *workspace) drawWorkflowDetails(p painter, r rect) {
	info := w.mods.workflowDetail
	if info == nil {
		return
	}
	p.line(r, 0, w.menu, p.Text, p.Canvas, true)
	var rows []line
	add := func(text, color string, bold bool) {
		for _, part := range wrap(text, r.w-4) {
			rows = append(rows, line{part, color, bold})
		}
	}
	add(info.ref.name, p.Text, true)
	if w.menu == workflowDetailMenu {
		add(info.ref.id, p.Muted, false)
	} else if info.reuse {
		add("Cannot add duplicate fields · Reuse existing answers instead", p.Muted, false)
	} else if info.problem != "" {
		add("Cannot add · "+info.problem, p.Warning, false)
	} else {
		add("Ready · Adds fields and instructions", p.Muted, false)
	}
	for _, f := range info.fields {
		add(f, p.Text, false)
	}
	w.scroll = p.lines(rect{r.x, r.y + 1, r.w, r.h - 1}, rows, w.scroll, false)
}
