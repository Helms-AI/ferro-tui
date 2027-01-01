package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var dashboardCopyStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:copy|duplicate)\s+dashboard(?:\s+|:|$)`)
var dashboardCopyAs = regexp.MustCompile(`(?i)(?:^| )as(?: |$)`)
var dashboardCopyContinuation = regexp.MustCompile(`(?i)(?:^| )(?:and|then)(?: |$)|[?;!,]|\. `)

// An explicit copy stays local, even if its source is unavailable or the
// request needs correction. Only a successful preview consumes the draft.
func (w *workspace) dashboardCopyIntent(text string) bool {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := dashboardCopyStart.FindString(text)
	if prefix == "" {
		return false
	}
	args := text[len(prefix):]
	split := dashboardCopyAs.FindStringIndex(args)
	const hint = "Try “Copy dashboard Pulse as Release”"
	if split == nil || strings.HasSuffix(prefix, ":") || clean(text) != text {
		w.notice = hint
		return true
	}
	source, name := strings.TrimSpace(args[:split[0]]), strings.TrimSpace(args[split[1]:])
	if source == "" || name == "" || dashboardCopyAs.MatchString(name) || dashboardCopyContinuation.MatchString(name) {
		w.notice = hint
		return true
	}
	e := w.dashboardCopySource(source)
	if e != nil && w.copyDashboard(*e, name) {
		w.draft.set("")
	}
	return true
}

// Prefer an exact ID over display names. A unique name is insufficient
// when a second registration shares the ID used for subsequent checks.
func (w *workspace) dashboardCopySource(source string) *mod.Entry {
	ids := w.mods.catalogIndex().byID
	const ambiguous = "Multiple Mods match · check names and IDs in F9"
	var chosen *mod.Entry
	if matches := ids[source]; len(matches) > 0 {
		chosen = &w.mods.entries[matches[0]]
	} else {
		for i := range w.mods.entries {
			entry := &w.mods.entries[i]
			if strings.EqualFold(entry.Name, source) {
				if chosen != nil {
					w.notice = ambiguous
					return nil
				}
				chosen = entry
			}
		}
	}
	if chosen == nil || chosen.ID == "" {
		w.notice = "Choose a saved dashboard · F9 to browse"
		return nil
	}
	if len(ids[chosen.ID]) != 1 {
		w.notice = ambiguous
		return nil
	}
	return chosen
}
