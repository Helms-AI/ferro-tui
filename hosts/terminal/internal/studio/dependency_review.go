package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// An explicit different ID creates an independent Mod. Never silently
// redirect the intended repair to a generated name after a catalog reload.
func (w *workspace) checkDependencySave(r *linkRepair, id string, m mod.Manifest) bool {
	if r == nil || r.broken.id != id {
		return true
	}
	if !w.missingDependencyCurrent(*r) {
		return false
	}
	if r.broken.dashboard {
		if m.SchemaVersion != dashboardSchema {
			w.notice = "Choose a dashboard for this link"
			return false
		}
		if r.broken.metrics && len(m.ProjectedMetrics()) == 0 {
			w.notice = "Add a metric before saving this source"
			return false
		}
	} else if m.SchemaVersion != formSchema || len(m.Fields) == 0 || len(m.Commands) != 1 || m.Commands[0].Action != "render" {
		w.notice = "Choose a render-only workflow for this link"
		return false
	}
	return true
}

func (r linkRepair) saveSummary(id string) string {
	if id != r.broken.id {
		return "Independent Mod · " + r.source.name + " still references " + r.broken.id
	}
	return "Referenced by " + r.source.name + " · " + r.broken.label()
}
