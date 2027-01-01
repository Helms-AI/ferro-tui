package studio

import (
	"regexp"
	"strings"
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
	if w.copyDashboardFrom(source, name, nil) {
		w.draft.set("")
	}
	return true
}
