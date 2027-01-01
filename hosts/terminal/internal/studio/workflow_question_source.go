package studio

import (
	"errors"
	"maps"
	"strings"
)

func (w *workspace) workflowQuestionSource(name string) (questionSnapshot, error) {
	e, err := w.verifiedWorkflowSource(name)
	if err != nil {
		return questionSnapshot{}, err
	}
	// Unlike modContext, never refresh a result while selecting it for sharing.
	stale := errors.New("Open the workflow and render the brief again")
	f := w.mods.forms[e.ID]
	if f == nil || f.path != e.Path || f.renderID != e.Commands[0].ID || strings.TrimSpace(f.result) == "" ||
		f.provenance == nil || f.provenance.command != f.renderID || f.provenance.tool != "" || len(f.fields) != len(e.Fields) {
		return questionSnapshot{}, stale
	}
	for _, field := range e.Fields {
		if f.fields[field.ID] == nil || f.kinds[field.ID] != field.Kind {
			return questionSnapshot{}, stale
		}
	}
	fields := f.values()
	if !maps.Equal(fields, f.provenance.fields) {
		return questionSnapshot{}, stale
	}
	preview, err := e.PreviewTemplate(fields)
	if err != nil || preview.Template != f.result {
		return questionSnapshot{}, stale
	}
	return questionSnapshot{reviewQuestion: e.ReviewQuestion, id: e.ID, path: e.Path, digest: e.Digest, label: e.Name, body: f.result}, nil
}
