package studio

import "fmt"

// Consent is tied to one registered version. Changing it never invokes a Mod.
func (w *workspace) stageModConsent(text string) bool {
	name, grant, matched, err := parseModConsent(text)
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
	e, err := w.uniqueModSource(name, "Choose a registered Mod · F9 to browse")
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.mods.catalogIndex().duplicatePaths[e.Path] || e.Disabled || e.Problem != "" || !e.Current() {
		w.notice = "Check this Mod in F9 before continuing"
		return true
	}
	if e.ChatEnabled == grant {
		w.notice = "Chat access already off"
		if grant {
			w.notice = "Chat access already granted"
		}
		return true
	}
	snapshot, request := *e, w.draft.text()
	question := fmt.Sprintf("Revoke Chat access for %q (%s) across projects?\nThe Mod stays enabled. This stops future sharing with Chat providers.", e.Name, e.ID)
	if grant {
		question = modAccessQuestion(snapshot)
	}
	w.ask(question, func() {
		if !w.canPreviewTemplate() {
			return
		}
		if err := w.modCatalog().SetReviewedChatEnabled(snapshot, grant); err != nil {
			w.notice = err.Error()
			return
		}
		if w.draft.text() == request {
			w.draft.set("")
		}
		w.beginModScan("", true)
	})
	if grant {
		w.approval = modAccessApproval
	}
	return true
}
