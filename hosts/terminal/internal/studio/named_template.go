package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const namedTemplatePrefix = `(?i)^(?:please +)?(?:create|build) +(?:me +)?a +(dashboard|workflow|form) +(?:named|called) +`

var namedTemplateStart = regexp.MustCompile(namedTemplatePrefix + `(?s:.*?) +using +(?:templates?|saved +workflows)\b`)
var workflowCompositionTarget = regexp.MustCompile(namedTemplatePrefix + sectionTitlePattern + ` +using +(templates|saved +workflows) +(.+)$`)
var namedTemplateTarget = regexp.MustCompile(namedTemplatePrefix + sectionTitlePattern + ` +using +template +` + sectionTitlePattern + `\.?$`)

func starterSchema(dashboard bool) int {
	if dashboard {
		return dashboardSchema
	}
	return formSchema
}

func (w *workspace) namedTemplate(text string) bool {
	text = strings.TrimSpace(text)
	if !namedTemplateStart.MatchString(text) {
		return false
	}
	if match := workflowCompositionTarget.FindStringSubmatch(strings.TrimSuffix(text, ".")); match != nil && clean(text) == text && !strings.EqualFold(match[1], "dashboard") {
		title, valid := sectionTitle(match[2])
		if !valid {
			w.notice = "Choose a workflow name"
			return true
		}
		if w.canPreviewTemplate() && w.availableModName(title) {
			w.composeWorkflowStarters(title, match[4], text, !strings.EqualFold(match[3], "templates"))
		}
		return true
	}
	match := namedTemplateTarget.FindStringSubmatch(text)
	const hint = "Try “Create a workflow called Brief using template mission-planning”"
	if match == nil || clean(text) != text {
		w.notice = hint
		return true
	}
	title, valid := sectionTitle(match[2])
	template, ok := sectionTitle(match[3])
	if !valid || !ok {
		w.notice = hint
		return true
	}
	if !w.canPreviewTemplate() || !w.availableModName(title) {
		return true
	}
	dashboard := strings.EqualFold(match[1], "dashboard")
	m, err := mod.BundledDraft(mod.StarterRequest{SchemaVersion: starterSchema(dashboard), Template: template, Title: title})
	if err != nil {
		w.notice = err.Error()
		return true
	}
	w.previewStarter(m, dashboard, nil)
	return true
}
