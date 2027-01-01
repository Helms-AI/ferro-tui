package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const diagnosisMenu = "Mod status"

func (w *workspace) diagnoseMod(text string) bool {
	name, matched, err := parseModDiagnosis(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	e, err := w.uniqueModSource(name, "Choose a registered Mod · F9 to browse")
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.mods.catalogIndex().duplicatePaths[e.Path] {
		w.notice = "Multiple Mods share this file · Check F9"
		return true
	}
	w.mods.path = e.Path
	w.mods.diagnosis = libraryRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest}
	w.menuAt(diagnosisMenu)
	w.inspectTaskTable(e)
	w.draft.set("")
	return true
}

func (w *workspace) diagnosisSource() *mod.Entry {
	e := w.selectedMod()
	if !w.mods.diagnosis.matches(e) {
		return nil
	}
	index := w.mods.catalogIndex()
	if index.duplicatePaths[e.Path] || len(index.byID[e.ID]) != 1 {
		return nil
	}
	return e
}

func (w *workspace) diagnosisKey(k *tcell.EventKey) {
	switch k.Key() {
	case tcell.KeyRune:
		if k.Rune() == 't' && k.Modifiers() == tcell.ModNone {
			w.reviewTaskRepair()
			return
		}
		if k.Rune() == 'r' && k.Modifiers() == tcell.ModNone {
			w.chooseBrokenLink()
		}
	case tcell.KeyEscape:
		if !w.restoreDiagnosisReturn(w.mods.diagnosisBack) {
			w.dismissMenuTo("")
		}
	case tcell.KeyCtrlC:
		w.menuAt("")
	case tcell.KeyEnter:
		if w.diagnosisSource() != nil {
			w.menuAt(modDetailMenu)
		}
	case tcell.KeyDown:
		w.scroll++
	case tcell.KeyUp:
		w.scroll = max(0, w.scroll-1)
	case tcell.KeyPgUp, tcell.KeyPgDn:
		w.page(k.Key())
	}
}

func (w *workspace) drawDiagnosis(p painter, r rect) {
	e := w.diagnosisSource()
	if e == nil {
		p.line(r, 0, "Mod changed · reopen status", p.Warning, p.Canvas, true)
		return
	}
	provider := w.provider()
	status := e.Availability(provider.ID)
	title, hint := "Ready offline", "Choose a provider to use Chat."
	tone := p.Text
	switch status.State {
	case mod.AvailabilityDisabled:
		title, hint = "Disabled", "Choose Enable in Manage."
	case mod.AvailabilityBroken:
		title, hint, tone = "Needs repair", "Check details in Manage.", p.Warning
	case mod.AvailabilityBindingError:
		title, hint, tone = "Repair the "+provider.Name+" binding", "Review the provider in Manage.", p.Warning
	case mod.AvailabilityUnbound:
		title, hint = "No route for "+provider.Name, "Rescan Mods or switch providers."
	case mod.AvailabilityReady:
		if provider.ID != "" && provider.ID != "offline" {
			title, hint = "Ready for "+provider.Name, "Choose Enable in Chat to share."
			if status.ChatEnabled {
				hint = "Each run still needs approval."
			}
		}
	}
	access := "Chat access · Off"
	if status.ChatEnabled {
		access = "Chat access · Granted"
	}
	p.line(r, 0, diagnosisMenu, p.Text, p.Canvas, true)
	var rows []line
	details := []line{{e.Name, p.Text, true}, {title, tone, true}, {access, p.Muted, false}, {hint, p.Text, false}}
	if e.SchemaVersion == 2 && e.Problem == "" {
		if issue := w.mods.taskDiagnosis.issue; issue != "" {
			details = append(details, line{issue, p.Warning, false})
			if w.canRepairTasks(e) {
				details = append(details, line{"t Repair tasks · Preview", p.Text, true})
			}
		}
		section := ""
		for _, dest := range mod.DashboardDestinations(e.Manifest) {
			link, ok := linkedDestination(mod.DestinationID(dest))
			if !ok {
				continue
			}
			if section != link.label() {
				section = link.label()
				details = append(details, line{section + " links", p.Text, true})
			}
			target, status := w.resolveLink(link)
			color := p.Muted
			if target == nil {
				color = p.Warning
			}
			details = append(details, line{link.id + " · " + status, color, false})
		}
		seen := make(map[string]bool)
		for id := range e.Manifest.MetricReferences() {
			if seen[id] {
				continue
			}
			if len(seen) == 0 {
				details = append(details, line{"Shared metrics", p.Text, true})
			}
			seen[id] = true
			target, status := w.metricSource(e.ID, id)
			color := p.Muted
			if target == nil {
				color = p.Warning
			}
			details = append(details, line{id + " · " + status, color, false})
		}
	}
	for _, row := range details {
		for _, part := range wrap(clean(row.s), max(1, r.w-4)) {
			row.s = part
			rows = append(rows, row)
		}
	}
	w.scroll = p.lines(rect{r.x, r.y + 1, r.w, r.h - 1}, rows, w.scroll, false)
}
