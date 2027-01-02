package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var textWorkflowStart = regexp.MustCompile(`(?is)^(?:please +)?(?:build|create) +(?:me +)?a +(?:workflow|form) +(?:called|named) +(.+?) +with +(?:text +)?fields?\b`)
var workflowClause = regexp.MustCompile(`(?i)^(?:run|send|execute|save|publish|install|delete|open|submit|launch|export|create|add) +`)

func (w *workspace) startTextWorkflow(text, reviewPane string) bool {
	raw := strings.TrimSpace(text)
	match := textWorkflowStart.FindStringSubmatch(raw)
	if match == nil {
		return false
	}
	const hint = "Try “Build a workflow called Release with fields Branch, Owner and Notes”"
	title := strings.TrimSpace(match[1])
	if len(raw) > 2048 || clean(raw) != raw || strings.ContainsAny(raw, "\n\r") || dashboardCopyContinuation.MatchString(title) || strings.ContainsAny(title, "|&:") {
		w.notice = hint
		return true
	}
	if !w.canPreviewTemplate() || !w.availableModName(title) {
		return true
	}
	args := strings.TrimSpace(strings.TrimSuffix(raw[len(match[0]):], "."))
	labels := compositionSeparator.Split(args, mod.FormCapabilities().MaxFields+1)
	for _, label := range labels {
		if !fieldLabelPhrase.MatchString(label) || fieldClause.MatchString(label) || workflowClause.MatchString(label) || choiceDelimiter.MatchString(label) {
			w.notice = hint
			return true
		}
	}
	m, err := mod.TextWorkflow(title, labels)
	if err != nil {
		w.notice = err.Error()
	} else if w.previewFormTemplate(m) {
		w.mods.builder.reviewPane = reviewPane
		w.draft.set("")
	} else {
		w.notice = "Check the workflow name and fields"
	}
	return true
}
