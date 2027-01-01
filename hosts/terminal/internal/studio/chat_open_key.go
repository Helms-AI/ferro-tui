package studio

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var shortcutRequest = regexp.MustCompile(`(?i)^(?:please +)?(set|clear) +shortcut(?: +([^ ]+))? +for +(dashboard|workflow)(?:\s+|[:;,!?.]|$)`)

func (w *workspace) stageShortcut(text string) bool {
	match := shortcutRequest.FindStringSubmatch(text)
	if match == nil {
		return false
	}
	const example = "Set shortcut Alt+3 for dashboard Desk"
	name, _, err := namedModRequest(text, shortcutRequest, example)
	key := mod.OpenKey(strings.TrimPrefix(strings.ToLower(match[2]), "alt+"))
	clear := strings.EqualFold(match[1], "clear")
	if err != nil || clear && match[2] != "" || !clear && (!key.Valid() || len(match[2]) != 5) {
		w.notice = "Try “" + example + "” or “Clear shortcut for workflow Daily”"
		return true
	}
	if !w.canPreviewTemplate() {
		return true
	}
	selector := newPaneModRef(name, match[3])
	e, problem := selector.resolve(w)
	if problem != "" {
		w.notice = problem
		return true
	}
	if e.OpenKey == key {
		w.notice = "Shortcut already set"
		if clear {
			w.notice = "No shortcut to clear"
		}
		return true
	}
	if w.keyTaken(key, e.ID) {
		w.notice = "Shortcut conflict · Search F9 for Alt+" + string(key)
		return true
	}
	next := e.Manifest
	next.OpenKey = key
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		w.notice = "Cannot prepare shortcut"
		return true
	}
	request := w.draft.text()
	display := func(k mod.OpenKey) string {
		if k == "" {
			return "None"
		}
		return "Alt+" + string(k)
	}
	review := fmt.Sprintf("Update F9 shortcut for %q across projects?\n%s → %s\n%s\nChat access will turn off. No commands will run.", e.Name, display(e.OpenKey), display(key), e.Path)
	w.ask(review, func() {
		if !w.canPreviewTemplate() {
			return
		}
		current, issue := selector.resolve(w)
		if issue != "" || w.draft.text() != request || w.keyTaken(key, current.ID) {
			w.notice = "Shortcut or Mod changed · Review again"
			return
		}
		if err := w.modCatalog().Save(current.Path, current.Digest, string(raw)+"\n"); err != nil {
			w.notice = err.Error()
			return
		}
		w.draft.set("")
		w.notice = "Shortcut saved · F9 to browse"
		if w.mods.paused {
			w.notice = "Shortcut saved · Rescan in F9 to use it"
		}
		w.beginModScan("", false)
	})
	return true
}

func (w *workspace) keyTaken(key mod.OpenKey, except string) bool {
	if key == "" {
		return false
	}
	for _, e := range w.mods.entries {
		if e.ID != except && e.OpenKey == key && canRevise(e) {
			return true
		}
	}
	return false
}
