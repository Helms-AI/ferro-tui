package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const starterTabPrefix = `(?i)^(?:please +)?(?:create|build) +(?:me +)?a +dashboard +(?:named|called) +`

var starterTabStart = regexp.MustCompile(starterTabPrefix + `(?s:.*)\bwith +tabs\b`)
var starterTabTarget = regexp.MustCompile(starterTabPrefix + sectionTitlePattern + ` +with +tabs +(.+)$`)

func (w *workspace) createStarterTabs(text string) bool {
	raw := strings.TrimSpace(text)
	if !starterTabStart.MatchString(raw) {
		return false
	}
	const hint = "Try “Create a dashboard called Ops with tabs Git dashboard and Agent monitor”"
	match := starterTabTarget.FindStringSubmatch(strings.TrimSuffix(raw, "."))
	if match == nil || clean(text) != text {
		w.notice = hint
		return true
	}
	title, valid := sectionTitle(match[1])
	templates, ok := dashboardTitleList(match[2], true, 4)
	if !valid || !ok {
		w.notice = hint
		return true
	}
	if !w.canPreviewTemplate() || !w.availableModName(title) {
		return true
	}
	history, err := mod.StarterTabs(mod.StarterTabsRequest{Title: title, Templates: templates})
	if err != nil {
		w.notice = err.Error()
		return true
	}
	// Move a separate cursor to the base for the builder's change summary.
	previous := history
	previous.Undo()
	base, _ := previous.Current()
	next := modBuilder{history: history, focus: true}
	next.preview.update(base)
	next.instruction.set(raw)
	next.showPackTabs()
	w.openTemplatePreview(next)
	w.draft.set("")
	return true
}
