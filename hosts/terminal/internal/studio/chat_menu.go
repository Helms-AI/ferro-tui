package studio

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var moveMenuStart = regexp.MustCompile(`(?i)^(?:please +)?move +(dashboard|workflow) +`)
var moveMenuWord = regexp.MustCompile(`(?i)\bmenu\b`)
var moveMenuDestination = regexp.MustCompile(`(?i) +to +(?:the +)?([\pL\pN][\pL\pN\pM _&-]*) +menu\.?$`)

func moveMenuRequest(text string) bool {
	return moveMenuStart.MatchString(text) && moveMenuWord.MatchString(text)
}

func (w *workspace) stageMenuMove(text string) bool {
	if !moveMenuRequest(text) {
		return false
	}
	const example = "Move dashboard Desk to the Tools menu"
	parts := moveMenuDestination.FindStringSubmatch(text)
	if parts == nil || clean(text) != text {
		w.notice = "Try “" + example + "”"
		return true
	}
	name, _, err := namedModRequest(strings.TrimSuffix(text, parts[0]), moveMenuStart, example)
	dest := strings.TrimSpace(parts[1])
	if err != nil || len(dest) > 80 || repairModContinuation.MatchString(dest) {
		w.notice = "Choose one Mod and one menu"
		return true
	}
	if !w.canPreviewTemplate() {
		return true
	}
	selector := newPaneModRef(name, moveMenuStart.FindStringSubmatch(text)[1])
	e, issue := selector.resolve(w)
	if issue != "" {
		w.notice = issue
		return true
	}
	for _, menu := range menuNames {
		if strings.EqualFold(menu, dest) {
			dest = menu
			break
		}
	}
	if e.Menu == dest {
		w.notice = "Mod already in this menu"
		return true
	}
	next := e.Manifest
	next.Menu, next.Before, next.After = dest, "", ""
	summary := fmt.Sprintf("Move %q across projects?\n%s → %s", e.Name, e.Menu, dest)
	if e.Before != "" || e.After != "" {
		summary += "\nPrevious menu position will be cleared."
	}
	w.reviewPlacement(selector, next, summary, "Menu")
	return true
}

// Only host-owned placement fields change here. Commands, fields and view
// content come from the verified source and never from a provider response.
func (w *workspace) reviewPlacement(selector *paneModRef, next mod.Manifest, summary, label string) {
	if err := mod.Validate(next); err != nil {
		w.notice = err.Error()
		return
	}
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		w.notice = "Cannot prepare this change"
		return
	}
	request := w.draft.text()
	review := summary + "\n" + selector.ref.path + "\nChat access will turn off. No commands will run."
	w.ask(review, func() {
		if !w.canPreviewTemplate() {
			return
		}
		current, issue := selector.resolve(w)
		if issue != "" || w.draft.text() != request || current.OpenKey != next.OpenKey && w.keyTaken(next.OpenKey, current.ID) {
			w.notice = "Mod or shortcut changed · Review again"
			return
		}
		if err := w.modCatalog().Save(current.Path, current.Digest, string(raw)+"\n"); err != nil {
			w.notice = err.Error()
			return
		}
		w.draft.set("")
		w.notice = label + " saved · F9 to browse"
		if w.mods.paused {
			w.notice = label + " saved · Rescan in F9 to use it"
		}
		w.beginModScan("", false)
	})
}
