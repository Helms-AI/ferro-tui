package studio

import (
	"bytes"
	"fmt"
	"strings"
)

const layoutCopyField = "Layout copy name"

func (w *workspace) stageLayoutRepair(text string) bool {
	name, from, to, matched, err := parseLayoutRepair(text)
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
	source, ok := w.prefs.Layouts[name]
	if !ok {
		w.notice = "Unknown layout · Try “Show my layouts”"
		return true
	}
	original, err := encodeLayoutDocument(name, source)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	copyLayout, count, err := w.replaceLayoutMod(source, from, to)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	dest := w.modNamed(to)
	path, digest := dest.Path, dest.Digest
	request := w.draft.text()
	current := func() bool {
		if !w.canPreviewTemplate() {
			return false
		}
		latest, err := encodeLayoutDocument(name, w.prefs.Layouts[name])
		e := w.modNamed(to)
		if err != nil || !bytes.Equal(original, latest) || w.layoutModIssue(from) == "" || w.layoutModIssue(to) != "" || e == nil || e.Path != path || e.Digest != digest || !e.Current() {
			w.notice = "Layout or Mod changed · Review the repair again"
			return false
		}
		return true
	}
	var review func(string)
	retry := func(value, notice string) { w.field(layoutCopyField, review); w.query.set(value); w.notice = notice }
	review = func(target string) {
		if !current() {
			return
		}
		if _, exists := w.prefs.Layouts[target]; exists {
			retry(target, "Choose an unused layout name")
			return
		}
		data, err := encodeLayoutDocument(target, copyLayout)
		if err != nil {
			retry(target, err.Error())
			return
		}
		remaining := ""
		if issues := w.layoutWarnings(copyLayout); len(issues) > 0 {
			remaining = "Remaining issues\n" + strings.Join(issues, "\n") + "\n\n"
		}
		w.notice = ""
		w.ask(fmt.Sprintf("Save %q as %q?\nMod %s → %s · Panes changed %d\nThe original stays unchanged.\n\n%s%s", name, target, from, to, count, remaining, data), func() {
			if current() {
				w.saveLayoutCopy(layoutDocument{Name: target, Layout: copyLayout, Version: layoutDocumentVersion}, request, "Layout copy saved")
			}
		})
	}
	suggestion := name + " copy"
	if !validLayoutName(suggestion) {
		suggestion = ""
	}
	retry(suggestion, "")
	return true
}
