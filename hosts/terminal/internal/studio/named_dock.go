package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const dockPrefix = `(?i)^(?:please +)?move +(?:the +)?chat +(?:pane +)?(?:(?:to +the +)?(left|right) +of|(above|below|underneath)) +(?:the +)?`

var modDockStart = regexp.MustCompile(dockPrefix + `(dashboard|workflow)(?:\s+|[:;,!?.]|$)`)
var namedDockPhrase = regexp.MustCompile(dockPrefix + `(project|tools|output|diagnostics|source|status|review)(?: +pane)?\.?$`)

type dockTarget struct {
	node    *node
	kind    string
	binding paneBinding
}

type dockMod struct {
	name   string
	schema int
	ref    libraryRef
}

func (selector *dockMod) resolve(w *workspace) (*mod.Entry, string) {
	const missing = "Choose an enabled dashboard or render-only workflow · F9 to browse"
	entry, err := w.uniqueModSource(selector.name, missing)
	if err != nil {
		return nil, err.Error()
	}
	if w.bindingEntry(entry.ID, entry.Path, selector.schema) != entry || !entry.Current() || (selector.ref.id != "" && !selector.ref.matches(entry)) {
		return nil, missing
	}
	selector.ref = libraryRef{entry.Name, entry.ID, entry.Path, entry.Digest}
	return entry, ""
}

func (w *workspace) showsDockMod(n *node, e *mod.Entry) bool {
	return n.Pane == "mod" && n.Mod == e.ID || w.boundForm(n) == e || w.boundDashboard(n) == e
}

func (w *workspace) visibleDockTarget(kind string, selector *dockMod) (dockTarget, int, string) {
	var e *mod.Entry
	if selector != nil {
		var problem string
		e, problem = selector.resolve(w)
		if problem != "" {
			return dockTarget{}, -1, problem
		}
	}
	var target dockTarget
	index := -1
	for _, t := range w.layout.tiles(w.frame.area, w.focus) {
		if e != nil {
			if !w.showsDockMod(t.pane, e) {
				continue
			}
		} else if t.pane.Pane != kind {
			continue
		}
		if index >= 0 {
			return dockTarget{}, -1, "Multiple matching panes · Use the Layout menu"
		}
		binding := w.binding(t.pane)
		if binding.Disabled {
			continue
		}
		target = dockTarget{t.pane, t.pane.Pane, binding}
		index = t.index
	}
	if index < 0 {
		return dockTarget{}, -1, "Show the target pane first"
	}
	return target, index, ""
}

func (w *workspace) namedChatDock(text string) bool {
	m := namedDockPhrase.FindStringSubmatch(strings.TrimSpace(text))
	var selector *dockMod
	if m == nil {
		m = modDockStart.FindStringSubmatch(strings.TrimSpace(text))
		if m == nil {
			return false
		}
		name, _, err := namedModRequest(text, modDockStart, "Move Chat below workflow Daily")
		if err != nil {
			w.notice = err.Error()
			return true
		}
		selector = newDockMod(name, m[3])

	}
	if w.active().Pane != "chat" || w.menu != "" || w.confirm != nil || w.pointer.dock != nil || w.zoom || w.frame.area.w <= 0 {
		w.notice = "Show Chat and the target pane first"
		return true
	}
	side, kind := strings.ToLower(m[1]+m[2]), strings.ToLower(m[3])
	if side == "underneath" {
		side = "below"
	}
	switch kind {
	case "project":
		kind = "files"
	case "diagnostics":
		kind = "output"
	}
	target, to, problem := w.visibleDockTarget(kind, selector)
	if problem != "" {
		w.notice = problem
		return true
	}
	d := &dockIntent{source: w.active(), from: w.focus, to: to, side: side, keyboard: true, request: w.draft.text(), target: target, selector: selector}
	if plan := d.plan(w); plan.blocked != "" {
		w.notice = plan.blocked
		return true
	}
	w.pointer.dock = d
	return true
}
