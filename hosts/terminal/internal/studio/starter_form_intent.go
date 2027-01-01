package studio

import (
	"regexp"
	"strings"
)

const starterPattern = `(?i)^(?:please +)?(?:build|create|design) +(?:me +)?(?:an? +)?(?:new +)?(greeting|status +report) +form`

var starterFormPhrase = regexp.MustCompile(starterPattern + `\.?$`)
var namedStarterPhrase = regexp.MustCompile(starterPattern + `(?s) +(?:called|named)\b(.*)$`)

// Match the whole instruction so a local preview never drops extra requests.
func starterFormRequest(text string) (title string, matched bool) {
	match := starterFormPhrase.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return "", false
	}
	return starterTitle(match[1]), true
}
func starterTitle(kind string) string {
	if strings.EqualFold(kind, "greeting") {
		return "Greeting"
	}
	return "Status report"
}

func (w *workspace) namedStarter(text string) bool {
	match := namedStarterPhrase.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return false
	}
	title := strings.TrimSuffix(strings.TrimSpace(match[2]), ".")
	if title == "" || clean(text) != text || dashboardCopyContinuation.MatchString(title) || strings.ContainsAny(title, "|&:") {
		w.notice = "Try “Create a status report form called Daily”"
		return true
	}
	if !w.canPreviewTemplate() || !w.availableModName(title) {
		return true
	}
	starter := starterTitle(match[1])
	m, err := namedFormDraft(starter, title)
	if err != nil || !w.previewFormTemplate(m) {
		w.notice = "Starter form unavailable"
		return true
	}
	w.draft.set("")
	return true
}
