package studio

import "fmt"

// Changing registration availability never authorizes a Mod in Chat.
func (w *workspace) stageModActivation(text string) bool {
	name, enable, matched, err := parseModActivation(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if !w.canPreviewTemplate() {
		return true
	}
	source, err := w.uniqueModSource(name, "Choose a registered Mod · F9 to browse")
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.mods.catalogIndex().duplicatePaths[source.Path] || source.Digest == "" || (enable && source.Problem != "") {
		w.notice = "Check this Mod in F9 before continuing"
		return true
	}
	if source.Disabled != enable {
		w.notice = "Mod already enabled"
		if source.Disabled {
			w.notice = "Mod already disabled"
		}
		return true
	}
	snapshot, request := *source, w.draft.text()
	action, impact := "Disable", "Chat access turns off. Files stay on disk."
	if enable {
		action, impact = "Enable", "Chat access stays off. No commands will run."
	}
	if affected := w.dashboardImpact(snapshot); affected != "" {
		impact += "\n" + affected
	}
	question := fmt.Sprintf("%s %q across projects?\n%s\n%s", action, snapshot.Name, impact, snapshot.Path)
	w.ask(question, func() {
		if !w.canPreviewTemplate() {
			return
		}
		if err := w.modCatalog().SetReviewedEnabled(snapshot, enable); err != nil {
			w.notice = err.Error()
			return
		}
		if w.draft.text() == request {
			w.draft.set("")
		}
		w.beginModScan("", true)
	})
	return true
}
