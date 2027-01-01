package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const (
	repairMenu      = "Repair link"
	replacementMenu = "Choose replacement"
)

type linkRepair struct {
	source   libraryRef
	provider agent.Provider
	from     mod.DestinationID
	broken   linkedMod
	status   string
}

func (w *workspace) missingLinks() []linkRepair {
	e := w.diagnosisSource()
	if e == nil || w.bindingEntry(e.ID, e.Path, mod.DashboardCapabilities().SchemaVersion) != e {
		return nil
	}
	var out []linkRepair
	for _, value := range mod.DashboardDestinations(e.Manifest) {
		from := mod.DestinationID(value)
		if link, ok := linkedDestination(from); ok {
			if target, status := w.resolveLink(link); target == nil {
				out = append(out, linkRepair{w.mods.diagnosis, w.provider(), from, link, status})
			}
		}
	}
	seen := map[string]bool{}
	for id := range e.Manifest.MetricReferences() {
		if seen[id] {
			continue
		}
		seen[id] = true
		if target, status := w.metricSource(e.ID, id); target == nil {
			link := linkedMod{id: id, dashboard: true, metrics: true}
			out = append(out, linkRepair{w.mods.diagnosis, w.provider(), mod.DestinationID("dashboard:" + id), link, status})
		}
	}
	return out
}

func (w *workspace) chooseBrokenLink() {
	links := w.missingLinks()
	if len(links) == 0 || !w.canPreviewTemplate() {
		return
	}
	w.menuAt(repairMenu)
	rows := make([]option, len(links))
	for i, r := range links {
		label, _ := mod.DestinationLabel(r.from)
		if r.broken.metrics {
			label = "Metrics · " + r.broken.id
		}
		rows[i] = option{label, r.status, func() {
			if w.menu == repairMenu && i < len(w.mods.formChoices) && &rows[i] == &w.mods.formChoices[i] {
				w.chooseReplacement(r)
			}
		}}
	}
	w.mods.formChoices = rows
}

func (w *workspace) repairSource(r linkRepair) *mod.Entry {
	if !w.canPreviewTemplate() {
		return nil
	}
	var e *mod.Entry
	if d := w.mods.dependencies; d != nil && (w.menu == dependenciesMenu || w.menu == replacementMenu) {
		e = w.dependencyOwner(d.owner)
		if e == nil {
			return nil
		}
	} else {
		e = w.diagnosisSource()
	}
	target, status := w.repairTarget(r.source.id, r.broken)
	if !r.source.matches(e) || r.provider != w.provider() || target != nil || status != r.status || w.bindingEntry(e.ID, e.Path, mod.DashboardCapabilities().SchemaVersion) != e || !e.Current() {
		w.notice = "Links changed · Check the dashboard again"
		return nil
	}
	return e
}

func (w *workspace) chooseReplacement(r linkRepair) {
	e := w.repairSource(r)
	if e == nil {
		return
	}
	choices := w.repairCandidates(e, r.broken)
	if len(choices) == 0 {
		w.notice = "No compatible replacement available"
		return
	}
	w.menuAt(replacementMenu)
	w.mods.library = choices
	w.mods.repair = r
}

func (w *workspace) previewReplacement(ref libraryRef) {
	r := w.mods.repair
	e := w.repairSource(r)
	if e == nil {
		return
	}
	next := r.broken
	next.id = ref.id
	target, _ := w.repairTarget(r.source.id, next)
	if !ref.matches(target) || !target.Current() {
		w.notice = "Replacement changed · Reopen Mod status"
		return
	}
	prefix := "workflow:"
	if next.dashboard {
		prefix = "dashboard:"
	}
	var draft mod.Draft
	if err := draft.Push(revisionManifest(*e)); err != nil {
		w.notice = err.Error()
		return
	}
	var err error
	if next.metrics {
		err = draft.ReplaceMetricReference(r.broken.id, next.id)
	} else {
		err = draft.ReplaceDashboardDestination(r.from, mod.DestinationID(prefix+ref.id))
	}
	if err != nil {
		w.notice = err.Error()
		return
	}
	if w.reviseMod(*e) {
		b := &w.mods.builder
		b.history = draft
		after, _ := draft.Current()
		b.showRevision("Repair "+r.broken.label()+" link", after)
	}
}
