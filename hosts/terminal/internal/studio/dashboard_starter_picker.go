package studio

import (
	"errors"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const dashboardStarterMenu = "Choose dashboard template"

func (w *workspace) openDashboardStarters() bool {
	designs, err := mod.DashboardTemplates()
	if err != nil {
		w.notice = "Dashboard templates unavailable"
		return false
	}
	w.menuAt(dashboardStarterMenu)
	w.mods.templates = designs
	for _, m := range designs {
		w.mods.library = append(w.mods.library, libraryRef{name: m.Title, id: modID(m.Title)})
	}
	w.mods.library = append(w.mods.library, w.dashboardSnapshot()...)
	return true
}

// A saved source may have the same name as a built-in. Only the selected
// view is copied, without registration, placement or access settings.
func (w *workspace) dashboardStarterFrom(ref libraryRef, title string) (mod.Manifest, error) {
	if ref.path == "" {
		for _, m := range w.mods.templates {
			if m.Title == ref.name {
				if title == "" {
					title = m.Title
				}
				return mod.Dashboard(title, m.View)
			}
		}
	} else if e, err := w.verifiedDashboardSource(ref.id); err == nil && ref.matches(e) {
		if title == "" {
			title = e.Title
		}
		return mod.Dashboard(title, e.View)
	}
	return mod.Manifest{}, errors.New("Dashboard changed · reopen the picker")
}

func (w *workspace) previewMarkedTabs(title string, marks []libraryRef) {
	previews := make([]mod.Manifest, len(marks))
	for i, ref := range marks {
		m, err := w.dashboardStarterFrom(ref, "")
		if err != nil {
			w.notice = err.Error()
			w.reviewMark(i)
			return
		}
		previews[i] = m
	}
	history, err := mod.ComposeDashboardTabs(mod.DashboardTabsRequest{Title: title, Templates: previews})
	if err != nil {
		w.notice = err.Error()
		var source *mod.TabSourceError
		if errors.As(err, &source) {
			w.reviewMark(source.Index)
		}
		return
	}
	w.openComposedPreview(history, "Combine marked dashboards as tabs")
}
