package studio

import (
	"fmt"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func bindingReview(e mod.Entry, b mod.Binding) string {
	provider := agentLabel(b.Provider)
	if b.ObservedDigest == "" {
		return fmt.Sprintf("Retry the %s binding for %q?\n\nFerro will recreate the binding only if it is missing.", provider, e.Name)
	}
	return fmt.Sprintf("Replace the modified %s binding for %q?\n\n%s\n\nFerro will rebuild this file from the registered Mod. Local edits to this binding will be lost.", provider, e.Name, b.Path)
}

func (w *workspace) repairModRequest(text string) bool {
	name, matched, err := parseRepairMod(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	provider := w.provider()
	if provider.ID == "" {
		w.notice = "Select a provider in Settings to check its binding"
		return true
	}
	e, err := w.uniqueModSource(name, "Choose a registered Mod · F9 to browse")
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if e.Disabled || e.Problem != "" || w.mods.catalogIndex().duplicatePaths[e.Path] || !e.Current() {
		w.notice = "Check the Mod in F9 before repairing its binding"
		return true
	}
	for _, b := range e.Bindings {
		if b.Provider != provider.ID {
			continue
		}
		if b.Problem == "" {
			w.notice = "Binding ready · " + agentLabel(provider.ID)
			return true
		}
		reviewed := *e
		request := w.draft.text()
		w.ask(bindingReview(reviewed, b), func() {
			current, err := w.uniqueModSource(name, "Mod no longer available")
			if w.provider() != provider || err != nil || current.ID != reviewed.ID || current.Path != reviewed.Path || current.Digest != reviewed.Digest || w.mods.catalogIndex().duplicatePaths[reviewed.Path] {
				w.notice = "Mod or provider changed · Review again"
				return
			}
			if b.ObservedDigest == "" {
				err = reviewed.RetryBinding(b.Provider)
			} else {
				err = reviewed.RepairBinding(b.Provider)
			}
			if err == nil && w.draft.text() == request {
				w.draft.set("")
			}
			w.modChanged(err)
		})
		return true
	}
	w.notice = "No binding for " + agentLabel(provider.ID) + " · Rescan in F9"
	return true
}
