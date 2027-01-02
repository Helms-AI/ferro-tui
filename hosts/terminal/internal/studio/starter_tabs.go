package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const starterTabPrefix = `(?i)^(?:please +)?(?:create|build) +(?:me +)?a +dashboard +(?:named|called) +`

var starterTabStart = regexp.MustCompile(starterTabPrefix + `(?s:.*)\bwith +tabs\b`)
var savedTabSources = regexp.MustCompile(`(?i)^from +saved +dashboards +`)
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
	source := savedTabSources.FindString(match[2])
	templates, ok := templateTitleList(match[2][len(source):], true, 4)
	if !valid || !ok {
		w.notice = hint
		return true
	}
	if !w.canPreviewTemplate() || !w.availableModName(title) {
		return true
	}
	compose := mod.StarterTabs
	if source != "" {
		compose = w.savedDashboardTabs
	}
	history, err := compose(mod.StarterTabsRequest{Title: title, Templates: templates})
	if err != nil {
		w.notice = err.Error()
		return true
	}
	w.openComposedPreview(history, raw)
	return true
}

func (w *workspace) openComposedPreview(history mod.Draft, raw string) {
	// Move a separate cursor to the base for the builder's change summary.
	previous := history
	previous.Undo()
	base, _ := previous.Current()
	next := modBuilder{history: history, focus: true}
	next.preview.update(base)
	next.instruction.set(raw)
	combined, _ := history.Current()
	next.recordRevision(combined)
	if tabs := rootTabs(combined); len(tabs) > 0 {
		next.preview.selectRootTab(len(tabs) - 1)
	}
	w.openTemplatePreview(next)
	w.draft.set("")
}

// Copy verified views only. The new dashboard is an independent snapshot,
// without registrations, key bindings or provider settings from the sources.
func (w *workspace) savedDashboardTabs(req mod.StarterTabsRequest) (mod.Draft, error) {
	previews := make([]mod.Manifest, len(req.Templates))
	for i, name := range req.Templates {
		e, err := w.verifiedDashboardSource(name)
		if err != nil {
			return mod.Draft{}, err
		}
		previews[i], err = mod.Dashboard(e.Title, e.View)
		if err != nil {
			return mod.Draft{}, err
		}
	}
	return mod.ComposeDashboardTabs(mod.DashboardTabsRequest{Title: req.Title, Templates: previews})
}
