package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const createMissingPrefix = `(?i)^(?:please +)?(?:create|build) +(?:the +)?missing +(workflow|dashboard)\b`

var createMissingStart = regexp.MustCompile(createMissingPrefix)

const missingOwner = createMissingPrefix + ` +([a-z0-9_-]+) +for +(?:the +)?dashboard +` + sectionTitlePattern

var createMissingTarget = regexp.MustCompile(missingOwner + `\.?$`)
var missingWithTemplate = regexp.MustCompile(missingOwner + ` +using +template +` + sectionTitlePattern + `\.?$`)

func (w *workspace) createMissingFromChat(text string) bool {
	text = strings.TrimSpace(text)
	if !createMissingStart.MatchString(text) {
		return false
	}
	match := missingWithTemplate.FindStringSubmatch(text)
	if match == nil {
		match = createMissingTarget.FindStringSubmatch(text)
	}
	const hint = "Try “Create missing workflow release-gate for dashboard Desk”"
	if match == nil || clean(text) != text {
		w.notice = hint
		return true
	}
	name, ok := sectionTitle(match[3])
	if !ok {
		w.notice = hint
		return true
	}
	e, err := w.verifiedDashboardSource(name)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	target := mod.DestinationID(strings.ToLower(match[1]) + ":" + match[2])
	r := w.missingReference(e, target)
	if !r.canCreate() {
		w.notice = "Choose a missing target ID from Dashboard dependencies"
		return true
	}
	if w.missingDependencyCurrent(r) {
		if len(match) == 5 {
			starter, valid := sectionTitle(match[4])
			if !valid {
				w.notice = "Choose a built-in template name"
				return true
			}
			w.previewMissingStarter(r, starter)
		} else {
			w.pickStarter(r.broken.id, r.broken.dashboard, &r)
		}
	}
	return true
}

// A dashboard may supply both a link and a projection. Its replacement
// must support the stricter metric requirement even for a navigation link.
func (w *workspace) missingReference(e *mod.Entry, target mod.DestinationID) linkRepair {
	var r linkRepair
	if e == nil {
		return r
	}
	w.visitDependencies(e.Manifest, func(id mod.DestinationID, link linkedMod, child *mod.Entry, status string) {
		if id == target && child == nil && !r.broken.metrics {
			r = linkRepair{source: libraryRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest}, provider: w.provider(), from: id, broken: link, status: status}
		}
	})
	return r
}

// Named requests use bundled designs only. A saved Mod with the same
// label must never be read as an implicit source for this operation.
func (w *workspace) previewMissingStarter(r linkRepair, name string) {
	if !w.canPreviewTemplate() || !w.availableModName(r.broken.id) {
		return
	}
	m, err := dependencyStarter(r.broken, name)
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.previewStarter(m, r.broken.dashboard, &r)
}

func dependencyStarter(link linkedMod, name string) (mod.Manifest, error) {
	if link.dashboard {
		designs, err := mod.DashboardTemplates()
		if err != nil {
			return mod.Manifest{}, err
		}
		for _, m := range designs {
			if strings.EqualFold(m.Title, name) {
				return mod.Dashboard(link.id, m.View)
			}
		}
	} else {
		for _, s := range mod.WorkflowStarters().Starters {
			if strings.EqualFold(s.Title, name) {
				return mod.StarterDraft(s.Title, link.id)
			}
		}
	}
	return mod.Manifest{}, errors.New("Choose an exact built-in template or omit “using template”")
}
