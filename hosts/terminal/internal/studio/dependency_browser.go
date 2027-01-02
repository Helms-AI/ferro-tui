package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const dependenciesMenu = "Dashboard dependencies"

var dependencyStart = regexp.MustCompile(`(?i)^(?:please +)?(?:(?:show|list) +dependencies +(?:for|of) +(?:the +)?dashboard\b|what +does +(?:the +)?dashboard\b.* +depend +on\b)`)
var dependencyTargetName = regexp.MustCompile(`(?i)^(?:please +)?(?:(?:show|list) +dependencies +(?:for|of) +(?:the +)?dashboard +` + sectionTitlePattern + `|what +does +(?:the +)?dashboard +` + sectionTitlePattern + ` +depend +on)[?.]?$`)

type dependencyBrowser struct {
	owner    libraryRef
	parent   *dependencyBrowser
	children map[string]libraryRef
	repairs  map[string]linkRepair
	query    string
	choice   int
}

func (w *workspace) browseDependencies(text string) bool {
	text = strings.TrimSpace(text)
	if !dependencyStart.MatchString(text) {
		return false
	}
	match := dependencyTargetName.FindStringSubmatch(text)
	if match != nil && clean(text) == text {
		if name, ok := sectionTitle(match[1] + match[2]); ok {
			e, err := w.verifiedDashboardSource(name)
			if err != nil {
				w.notice = err.Error()
				return true
			}
			if !w.mods.catalogIndex().duplicatePaths[e.Path] {
				w.showDependencies(e)
				return true
			}
		}
	}
	w.notice = "Try “Show dependencies for dashboard Desk” with a unique dashboard"
	return true
}

func (w *workspace) showDependencies(e *mod.Entry) {
	w.menuAt(dependenciesMenu)
	d := &dependencyBrowser{owner: libraryRef{name: e.Name, id: e.ID, path: e.Path, digest: e.Digest}}
	w.mods.dependencies = d
	d.children = make(map[string]libraryRef)
	d.repairs = make(map[string]linkRepair)
	w.visitDependencies(e.Manifest, func(target mod.DestinationID, link linkedMod, child *mod.Entry, status string) {
		label := link.label() + " · " + link.id
		if child == nil {
			d.repairs[label] = linkRepair{source: d.owner, provider: w.provider(), from: target, broken: link, status: status}
		} else if link.dashboard {
			d.children[label] = libraryRef{name: child.Name, id: child.ID, path: child.Path, digest: child.Digest}
		}
		w.mods.formChoices = append(w.mods.formChoices, option{label, status, func() {
			if w.menu != dependenciesMenu || w.mods.dependencies != d {
				return
			}
			if w.dependencyOwner(d.owner) == nil {
				return
			}
			d.query, d.choice = w.query.text(), w.choice
			w.showDashboardUsage(target)
			w.mods.dependencies = d
		}})
	})
}

func (w *workspace) dependencyOwner(owner libraryRef) *mod.Entry {
	e := w.bindingEntry(owner.id, owner.path, dashboardSchema)
	if e == nil || !owner.matches(e) || !e.Current() {
		w.notice = "Dashboard changed · Check dependencies again"
		return nil
	}
	return e
}

func (w *workspace) restoreDependencies(d *dependencyBrowser) {
	if e := w.dependencyOwner(d.owner); e != nil {
		w.showDependencies(e)
		w.mods.dependencies.parent = d.parent
		w.query.set(d.query)
		w.choice = max(0, min(d.choice, len(w.options())-1))
	} else {
		w.dismissMenuTo("")
	}
}
