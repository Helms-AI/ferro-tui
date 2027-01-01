package studio

import (
	"bytes"
	"fmt"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const layoutExportField = "Export layout"

func (w *workspace) stageLayoutExport(text string) bool {
	name, value, matched, err := parseLayoutExport(text)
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
	saved, ok := w.prefs.Layouts[name]
	if !ok {
		w.notice = "Unknown layout · Try “Show my layouts”"
		return true
	}
	data, err := encodeLayoutDocument(name, saved)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	draft := w.draft.text()
	current := func() bool {
		if !w.canPreviewTemplate() {
			return false
		}
		next, err := encodeLayoutDocument(name, w.prefs.Layouts[name])
		if err != nil || !bytes.Equal(data, next) {
			w.notice = "Layout changed · Start export again"
			return false
		}
		return true
	}
	var review func(string)
	retry := func(path, notice string) { w.field(layoutExportField, review); w.query.set(path); w.notice = notice }
	review = func(path string) {
		if !current() {
			return
		}
		dest, err := w.templateExportDestination(path)
		if err != nil {
			retry(path, err.Error())
			return
		}
		w.notice = ""
		w.ask(fmt.Sprintf("Export saved layout %q?\n%s\nIncludes pane references and static notes. Excludes conversations, live data and permissions.\n\n%s", name, dest, data), func() {
			if !current() {
				return
			}
			checked, err := w.templateExportDestination(path)
			if err != nil {
				retry(path, err.Error())
				return
			}
			if checked != dest {
				retry(path, "Folder changed · Review the path")
				return
			}
			if err := mod.TemplateDocument(data).Create(dest); err != nil {
				retry(path, err.Error())
				return
			}
			if w.draft.text() == draft {
				w.draft.set("")
			}
			w.notice = "Exported layout · " + name
		})
	}
	retry(value, "")
	return true
}
