package studio

import (
	"regexp"
	"strings"
)

var modCopyStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:copy|duplicate)\s+(dashboard|form)(?:\s+|:|$)`)
var dashboardCopyAs = regexp.MustCompile(`(?i)(?:^| )as(?: |$)`)
var dashboardCopyContinuation = regexp.MustCompile(`(?i)(?:^| )(?:and|then)(?: |$)|[?;!,]|\. `)

// An explicit copy stays local, even if its source is unavailable or the
// request needs correction. Only a successful preview consumes the draft.
func (w *workspace) dashboardCopyIntent(text string) bool {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	match := modCopyStart.FindStringSubmatch(text)
	if match == nil {
		return false
	}
	prefix, form := match[0], strings.EqualFold(match[1], "form")
	args := text[len(prefix):]
	split := dashboardCopyAs.FindStringIndex(args)
	hint := "Try “Copy dashboard Pulse as Release”"
	if form {
		hint = "Try “Copy form Daily as Weekly”"
	}
	if split == nil || strings.HasSuffix(prefix, ":") || clean(text) != text {
		w.notice = hint
		return true
	}
	source, name := strings.TrimSpace(args[:split[0]]), strings.TrimSpace(args[split[1]:])
	if source == "" || name == "" || dashboardCopyAs.MatchString(name) || dashboardCopyContinuation.MatchString(name) ||
		form && (strings.Contains(name, "&&") || strings.Contains(name, "|")) {
		w.notice = hint
		return true
	}
	var opened bool
	if form {
		opened = w.copyFormFrom(source, name)
	} else {
		opened = w.copyDashboardFrom(source, name, nil)
	}
	if opened {
		w.draft.set("")
	}
	return true
}
