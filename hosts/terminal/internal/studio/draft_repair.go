package studio

import (
	"errors"
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type draftRepair struct {
	links      []linkRepair
	candidates []libraryRef
	revision   uint64
	owner      string
}

// Use the draft view for exclusions but never treat the reserved preview ID
// as a registered dashboard.
func (w *workspace) draftRepairSource() (*mod.Entry, libraryRef, error) {
	b := &w.mods.builder
	m, ok := b.history.Current()
	if !ok || m.SchemaVersion != dashboardSchema {
		return nil, libraryRef{}, errors.New("Open a dashboard preview first")
	}
	var source libraryRef
	if e := b.original; e != nil {
		source = libraryRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest}
		current := w.bindingEntry(e.ID, e.Path, dashboardSchema)
		if !source.matches(current) || !current.Current() {
			return nil, libraryRef{}, errors.New(revisionChanged)
		}
	} else if w.repairingSaveReview() {
		source.id = w.mods.wizard.manifest().ID
	}
	m.ID = source.id
	return &mod.Entry{Manifest: m}, source, nil
}

func (w *workspace) startDraftRepair() (*draftRepair, error) {
	e, source, err := w.draftRepairSource()
	if err != nil {
		return nil, err
	}
	d := &draftRepair{owner: e.ID, revision: w.mods.builder.history.Revision()}
	w.visitBrokenLinks(e.Manifest, func(from mod.DestinationID, link linkedMod, status string) {
		d.links = append(d.links, linkRepair{source: source, provider: w.provider(), from: from, broken: link, status: status})
	})
	if len(d.links) == 0 {
		return nil, errors.New("No broken links in this dashboard")
	}
	return d, nil
}

func (w *workspace) draftCandidates(d *draftRepair, r linkRepair) ([]libraryRef, error) {
	if d == nil || w.mods.builder.history.Revision() != d.revision || r.provider != w.provider() || !slices.Contains(d.links, r) {
		return nil, errors.New("Draft changed · check links again")
	}
	e, source, err := w.draftRepairSource()
	if err != nil {
		return nil, err
	}
	if target, status := w.repairTarget(e.ID, r.broken); source != r.source || e.ID != d.owner || target != nil || status != r.status {
		return nil, errors.New("Links changed · check again")
	}
	refs := w.repairCandidates(e, r.broken)
	if len(refs) == 0 {
		return nil, errors.New("No compatible replacement available")
	}
	return refs, nil
}

func (w *workspace) applyDraftRepair(d *draftRepair, r linkRepair, ref libraryRef) error {
	refs, err := w.draftCandidates(d, r)
	if err != nil {
		return err
	}
	next := r.broken
	next.id = ref.id
	target, _ := w.repairTarget(d.owner, next)
	if !slices.Contains(d.candidates, ref) || !slices.Contains(refs, ref) || !ref.matches(target) || !target.Current() {
		return errors.New("Replacement changed · check links again")
	}
	b := &w.mods.builder
	if next.metrics {
		err = b.history.ReplaceMetricReference(r.broken.id, next.id)
	} else {
		prefix := "workflow:"
		if next.dashboard {
			prefix = "dashboard:"
		}
		err = b.history.ReplaceDashboardDestination(r.from, mod.DestinationID(prefix+ref.id))
	}
	if err != nil {
		return err
	}
	after, _ := b.history.Current()
	if w.repairingSaveReview() && b.original == nil {
		// Save review did not submit the instruction currently being typed.
		b.comparison = noComparison
		b.redoAnswers = nil
		b.showRevision("Repair broken links", after)
	} else {
		b.recordRevision(after)
	}
	return nil
}

func (w *workspace) repairingSaveReview() bool {
	z := &w.mods.wizard
	v := w.mods.builder.repairs
	return z.fromBuilder && z.step == 5 && (w.menu == wizardMenu || w.menu == builderMenu && v != nil && v.fromReview)
}
