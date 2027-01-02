package studio

import (
	"bytes"
	"fmt"
	"maps"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const layoutImportField = "Import layout"

func (w *workspace) stageLayoutImport(text string) bool {
	path, alias, matched, err := parseLayoutImport(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if !w.canPreviewTemplate() {
		return true
	}
	request := w.draft.text()
	var review func(string)
	retry := func(value, notice string) { w.field(layoutImportField, review); w.query.set(value); w.notice = notice }
	review = func(value string) {
		if !w.canPreviewTemplate() {
			return
		}
		file, ok := w.templateFilePath(value)
		if !ok || !strings.HasSuffix(strings.ToLower(file), ".json") {
			retry(value, "Choose a layout .json file")
			return
		}
		raw, err := mod.ReadTemplateDocument(file)
		if err != nil {
			retry(value, err.Error())
			return
		}
		doc, err := decodeLayoutDocument(raw)
		if err != nil {
			retry(value, err.Error())
			return
		}
		if alias != "" {
			doc.Name = alias
		}
		data, err := encodeLayoutDocument(doc.Name, doc.Layout)
		if err != nil {
			retry(value, err.Error())
			return
		}
		available := func() bool {
			if _, exists := w.prefs.Layouts[doc.Name]; exists {
				w.notice = "Layout exists · Try “Import layout team.json as New layout”"
				return false
			}
			return true
		}
		if !available() {
			return
		}
		w.notice = ""
		report := ""
		if issues := w.layoutWarnings(doc.Layout); len(issues) > 0 {
			report = "Local dependencies\n" + strings.Join(issues, "\n") + "\n\n"
		}
		w.ask(fmt.Sprintf("Save layout %q without opening it?\n%s\nUses local panes and bindings. No commands will run on import.\n\n%s%s", doc.Name, file, report, data), func() {
			if !w.canPreviewTemplate() || !available() {
				return
			}
			current, err := mod.ReadTemplateDocument(file)
			if err != nil || !bytes.Equal(current, raw) {
				retry(value, "File changed · Review it again")
				return
			}
			w.saveLayoutCopy(doc, request, "Layout imported")
		})
	}
	retry(path, "")
	return true
}

func (w *workspace) saveLayoutCopy(doc layoutDocument, request, notice string) {
	if _, exists := w.prefs.Layouts[doc.Name]; exists {
		w.notice = "Layout exists · Choose another name"
		return
	}
	next := w.prefs
	next.Layouts = maps.Clone(next.Layouts)
	next.Layouts[doc.Name] = doc.Layout
	if err := next.save(w.config); err != nil {
		w.notice = "Cannot save layout · Check settings folder"
		return
	}
	w.prefs = next
	if w.draft.text() == request {
		w.draft.set("")
	}
	w.notice = notice + " · /load " + doc.Name
}
