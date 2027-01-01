package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

func (w *workspace) canPreviewTemplate() bool {
	if w.busy != "" || w.parallel.busy() || w.confirm != nil || w.chat.waiting || len(w.chat.queue) > 0 {
		w.notice = "Finish pending requests first"
		return false
	}
	current := &w.mods.builder
	if w.menu == builderMenu || current.history.Revision() > 0 || current.stage != builderChat || current.instruction.text() != "" {
		w.notice = "Finish the current Mod draft first"
		return false
	}
	return true
}

// Templates enter the same draft history as provider designs. Nothing is
// registered or shared until the user reviews a save or an edit request.
func (w *workspace) previewDashboardTemplate(m mod.Manifest) bool {
	if !w.canPreviewTemplate() {
		return false
	}
	next := modBuilder{focus: true}
	if m.SchemaVersion != mod.DashboardCapabilities().SchemaVersion || next.history.Push(m) != nil {
		w.notice = "Invalid dashboard template"
		return false
	}
	preview, _ := next.history.Current()
	next.preview.update(preview)
	// Suggest a complementary section from the open catalog without
	// reparsing templates during paint. A new revision clears the example.
	for _, candidate := range w.mods.templates {
		if candidate.Title == m.Title {
			continue
		}
		overlap := false
		for _, binding := range mod.DashboardCapabilities().Bindings {
			if mod.HasDashboardMetric(m.View, binding) && mod.HasDashboardMetric(candidate.View, binding) {
				overlap = true
				break
			}
		}
		if !overlap {
			next.preview.sectionExample = "Add " + candidate.Title + " as a section"
			break
		}
	}
	w.openTemplatePreview(next)
	return true
}

func (w *workspace) previewStarterForm(title string) {
	if !w.canPreviewTemplate() {
		return
	}
	m, err := starterFormDraft(title)
	if err != nil || !w.previewFormTemplate(m) {
		w.notice = "Starter form unavailable"
		return
	}
	w.draft.set("")
}

func (w *workspace) previewFormTemplate(m mod.Manifest) bool {
	next := modBuilder{focus: true}
	if next.history.Push(m) != nil {
		return false
	}
	next.preview.update(m)
	w.openTemplatePreview(next)
	return true
}

func (w *workspace) openTemplatePreview(next modBuilder) {
	w.mods.builder = next
	w.menuAt(builderMenu)
	w.notice = ""
}
