package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const starterMenu = "Workflow templates"

var starterChoicePhrase = regexp.MustCompile(`(?is)^(?:please +)?(?:create|build) +(?:me +)?a +(workflow|form|dashboard) +(?:called|named) +(.*?) +from +(?:a +)?template\b(.*)$`)

func (w *workspace) chooseStarter(text string) bool {
	raw := strings.TrimSpace(text)
	match := starterChoicePhrase.FindStringSubmatch(raw)
	if match == nil {
		return false
	}
	dashboard := strings.EqualFold(match[1], "dashboard")
	title := strings.TrimSpace(match[2])
	if clean(raw) != raw || strings.ContainsAny(raw, "\n\r|&:") || dashboardCopyContinuation.MatchString(title) || match[3] != "" && match[3] != "." {
		w.notice = "Try “Create a workflow called Weekly from a template”"
		if dashboard {
			w.notice = "Try “Create a dashboard called Desk from a template”"
		}
		return true
	}
	w.pickStarter(title, dashboard, nil)
	return true
}

func (w *workspace) pickStarter(title string, dashboard bool, missing *linkRepair) {
	if !w.canPreviewTemplate() || !w.availableModName(title) {
		return
	}
	request := w.draft.text()
	load := w.starterFrom
	if dashboard {
		if !w.openDashboardStarters() {
			return
		}
		load = w.dashboardStarterFrom
	} else {
		w.openWorkflowStarters(starterMenu)
	}
	w.mods.launcher.compose = missing == nil
	w.mods.libraryChoice = func(ref libraryRef) {
		if w.draft.text() != request {
			w.notice = "Draft changed · reopen the picker"
			return
		}
		if !w.canPreviewTemplate() || !w.availableModName(title) {
			return
		}
		if missing != nil && !w.missingDependencyCurrent(*missing) {
			return
		}
		if marks := w.mods.launcher.marked; w.mods.launcher.compose && len(marks) > 0 {
			if len(marks) > 1 {
				w.previewMarkedStarters(title, marks, load, dashboard)
				return
			}
			ref = marks[0]
		}
		m, err := load(ref, title)
		if err != nil {
			w.notice = err.Error()
			return
		}
		w.previewStarter(m, dashboard, missing)
	}
}

func (w *workspace) previewStarter(m mod.Manifest, dashboard bool, missing *linkRepair) {
	preview := w.previewFormTemplate
	if dashboard {
		preview = w.previewDashboardTemplate
	}
	if missing != nil && missing.broken.metrics && len(m.ProjectedMetrics()) == 0 {
		w.notice = "Choose a dashboard with its own metrics"
		return
	}
	if !preview(m) {
		if !dashboard {
			w.notice = "Cannot preview this workflow"
		}
		return
	}
	w.mods.builder.missing = missing
	if missing == nil {
		w.draft.set("")
	}
}

func (w *workspace) starterOptions() []option {
	rows := w.libraryOptions(w.menu, w.mods.libraryChoice)
	for i, ref := range w.mods.library {
		if ref.path == "" {
			rows[i].detail = "Built-in"
		} else {
			rows[i].detail = "Saved · " + ref.id
		}
	}
	return rows
}

// Only bundled designs lack a path. Never substitute a bundled design for a
// missing saved workflow with the same name or ID.
func (w *workspace) starterFrom(ref libraryRef, title string) (mod.Manifest, error) {
	if ref.path == "" {
		if title == "" {
			title = ref.name
		}
		return mod.StarterDraft(ref.name, title)
	}
	e, err := w.verifiedWorkflowSource(ref.id)
	if err != nil || !ref.matches(e) {
		return mod.Manifest{}, errors.New("Workflow changed · reopen the picker")
	}
	return workflowPreviewFrom(e, title)
}

func workflowPreviewFrom(e *mod.Entry, title string) (mod.Manifest, error) {
	if title == "" {
		title = e.Title
		if title == "" {
			title = e.Name
		}
	}
	return e.FormTemplate(title)
}

type starterLoader func(libraryRef, string) (mod.Manifest, error)

func (w *workspace) previewMarkedStarters(title string, marks []libraryRef, load starterLoader, dashboard bool) {
	previews := make([]mod.Manifest, len(marks))
	for i, ref := range marks {
		m, err := load(ref, "")
		if err != nil {
			w.notice = err.Error()
			w.reviewMark(i)
			return
		}
		previews[i] = m
	}
	var history mod.Draft
	var err error
	instruction := "Combine marked workflows"
	if dashboard {
		instruction = "Combine marked dashboards as tabs"
		history, err = mod.ComposeDashboardTabs(mod.DashboardTabsRequest{Title: title, Templates: previews})
	} else {
		history, err = mod.ComposeWorkflows(mod.WorkflowComposition{Title: title, Templates: previews})
	}
	if err != nil {
		w.notice = err.Error()
		var source *mod.CompositionSourceError
		if errors.As(err, &source) {
			w.reviewMark(source.Index)
		}
		return
	}
	w.openComposedPreview(history, instruction)
}

func (w *workspace) openWorkflowStarters(menu string) {
	w.menuAt(menu)
	for _, s := range mod.WorkflowStarters().Starters {
		w.mods.library = append(w.mods.library, libraryRef{name: s.Title, id: s.ID})
	}
	w.mods.library = append(w.mods.library, w.workflowSnapshot()...)
}
