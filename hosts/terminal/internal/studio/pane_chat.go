package studio

// Chat can only stage a reviewed Settings choice. The picker verifies the
// selected revision again at Enter, even if the catalog has since reloaded.
func (w *workspace) stagePaneRequest(text string) bool {
	if isNewExplorerReplacement(text) {
		if w.previewNamedDashboard("Project explorer") {
			w.mods.builder.reviewPane = "files"
		}
		return true
	}
	if paneGuideRequest.MatchString(text) {
		w.menuAt("Pane bindings")
		return true
	}
	pane, name, matched, err := parsePaneRequest(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if name == "" && showPaneChoices.MatchString(text) {
		w.chooseCurrentBinding(pane)
		return true
	}
	target := paneBinding{}
	if name != "" {
		e, err := w.verifiedDashboardSource(name)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		target = paneBinding{Dashboard: e.ID, Path: e.Path}
	}
	if !w.openPaneChoices(pane, target) {
		w.notice = "Dashboard unavailable · F9 to review"
	}
	return true
}
