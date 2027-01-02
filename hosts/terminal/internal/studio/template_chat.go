package studio

// Stage the user's words for correction. File reads and writes still require
// the same explicit field submission and review as the F9 flow.
func (w *workspace) stageTemplateRequest(text string) bool {
	request, ok := parseTemplateRequest(text)
	if !ok {
		return false
	}
	if request.Problem != "" {
		w.notice = request.Problem
		return true
	}
	if request.Pack && request.Source == "" {
		w.chooseLauncher(packSelectionMenu)
		return true
	}
	field := templateFileField
	if request.Source == "" {
		w.chooseTemplateFile()
	} else {
		entry, err := w.verifiedDashboardSource(request.Source)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		field = templateExportField
		if request.Pack {
			field = packExportField
		}
		w.reviewDashboardExport(*entry, field)
	}
	if w.menu == field && w.input != nil {
		w.query.set(request.Path)
	}
	return true
}
