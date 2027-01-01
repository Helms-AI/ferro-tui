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
		w.mods.launcher.tabs = missing == nil
	} else {
		w.menuAt(starterMenu)
		for _, s := range mod.WorkflowStarters().Starters {
			w.mods.library = append(w.mods.library, libraryRef{name: s.Title, id: s.ID})
		}
		w.mods.library = append(w.mods.library, w.workflowSnapshot()...)
	}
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
		if marks := w.mods.launcher.marked; w.mods.launcher.tabs && len(marks) > 0 {
			if len(marks) > 1 {
				w.previewMarkedTabs(title, marks)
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
		return mod.StarterDraft(ref.name, title)
	}
	e, err := w.verifiedWorkflowSource(ref.id)
	if err != nil || !ref.matches(e) {
		return mod.Manifest{}, errors.New("Workflow changed · reopen the picker")
	}
	return e.FormTemplate(title)
}
