package studio

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const modSetup = "Mod activity"

type modEvent struct {
	progress  mod.Progress
	entries   []mod.Entry
	roots     []string
	providers []agent.Provider
	done      bool
	err       error
}
type modWorkspace struct {
	plans                             *planPicker
	shortcutBack                      shortcutSearch
	metricMarks                       metricMarks
	taskDiagnosis                     taskDiagnosis
	diagnosisBack                     *diagnosisReturn
	dependencies                      *dependencyBrowser
	usageTarget                       mod.DestinationID
	designPageRows                    int
	repair                            linkRepair
	contextActions                    *contextActions
	tables                            *tableSearch
	handoff                           *handoffPicker
	taskTarget                        taskSelection
	taskTitle                         string
	diagnosis                         libraryRef
	libraryChoice                     func(libraryRef)
	librarySearch                     librarySearch
	formTarget                        stagedForm
	workflow                          *workflowSelection
	bindingParent                     string
	bindingRows                       []option
	formChoices                       []option
	starters                          starterGuideState
	pack                              []mod.Manifest
	templateDetail                    *templateInspection
	workflowDetail                    *workflowInspection
	launcher                          modLauncher
	library                           []libraryRef
	pausedRefs                        []pausedModRef
	inspection                        dashboardInspection
	templates                         []mod.Manifest
	index                             modIndex
	builder                           modBuilder
	openTarget                        *savedMod
	reviewPane                        string
	reloadOrigin                      *paneState
	running                           *modRequest
	registry                          *mod.Catalog
	events                            chan modEvent
	cancel                            context.CancelFunc
	progress, activity                []mod.Progress
	entries                           []mod.Entry
	roots                             []string
	openID, path, group, issue        string
	manual, details                   bool
	paused, reselect, scanned, plugin bool
	wizard                            modWizard
	forms                             map[string]*modForm
	edit                              *modDocument
}
type modDocument struct {
	recovery bool
	issue    *mod.JSONLocationError
	height   int
	entry    mod.Entry
	buffer   editor
}
type modForm struct {
	provenance       *modResult
	primary          mod.Command
	path             string
	order            []string
	reselect         bool
	fields           map[string]*editor
	kinds            map[string]string
	chosen           int
	result, renderID string
}

func (w *workspace) modCatalog() *mod.Catalog {
	if w.mods.registry == nil {
		w.mods.registry = mod.Open(w.config)
	}
	return w.mods.registry
}
func (w *workspace) modByName(name string) *mod.Entry {
	if e := w.modNamed(name); e != nil {
		return e
	}
	for i, e := range w.mods.entries {
		if e.ID != "" && strings.EqualFold(e.Name, name) && !e.Disabled && e.Problem == "" {
			return &w.mods.entries[i]
		}
	}
	return nil
}
func (w *workspace) selectedMod() *mod.Entry {
	if i, ok := w.mods.catalogIndex().byPath[w.mods.path]; ok && w.mods.entries[i].Path == w.mods.path {
		return &w.mods.entries[i]
	}
	return nil
}
func (m *modWorkspace) stop() {
	m.reloadOrigin = nil
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
		m.events = nil
	}
}

func (w *workspace) beginModScan(openID string, manual bool) {
	m := &w.mods
	if (m.events != nil || m.paused) && !manual {
		return
	}
	m.paused = false
	m.stop()
	m.openTarget = nil
	m.reviewPane = ""
	catalog := w.modCatalog()
	ctx, cancel := context.WithCancel(context.Background())
	updates := make(chan modEvent, 32)
	m.events, m.cancel, m.openID, m.manual = updates, cancel, openID, manual
	m.progress = nil
	m.plugin = false
	if manual {
		m.details = false
		w.menuAt(modSetup)
	}
	go func() {
		providers := agent.Discover()
		ids := make([]string, 0, len(providers))
		for _, a := range providers {
			ids = append(ids, a.ID)
		}
		entries, err := catalog.Scan(ctx, ids, func(p mod.Progress) {
			select {
			case updates <- modEvent{progress: p}:
			case <-ctx.Done():
			}
		})
		roots, rootErr := catalog.Roots()
		if err == nil {
			err = rootErr
		}
		select {
		case updates <- modEvent{entries: entries, roots: roots, providers: providers, err: err, done: true}:
		case <-ctx.Done():
		}
	}()
}

// A hidden Status pane may miss every frame between removal and a later
// reinstall. Reconcile each accepted catalog before input can resume.
func (w *workspace) reconcileStatusForms() {
	w.checkSavedForms(false)
	for _, n := range w.layout.leaves() {
		if n.state == nil || n.state.statusForm == nil {
			continue
		}
		view := n.state.statusForm
		e := w.boundForm(n)
		if e == nil || e.ID != view.id || e.Path != view.path || w.provider().ID != view.provider {
			n.state.statusForm = nil
			continue
		}
		if view.digest != e.Digest {
			// Keep only compatible fields. Even a return to the old digest
			// must wait for a fresh paint and explicit preview selection.
			view.form = reconcileModInputs(*e, view.form)
			view.digest = ""
		}
	}
}

func (w *workspace) receiveMods(event modEvent) {
	m := &w.mods
	if !event.done {
		if !m.manual && w.showNewPlugin(event.progress) {
			m.manual = true
			m.details = false
			w.notice = ""
			w.menuAt(modSetup)
		}
		if len(m.progress) == 96 {
			m.progress = m.progress[1:]
		}
		m.progress = append(m.progress, event.progress)
		return
	}
	origin := m.reloadOrigin
	m.stop()
	manual := m.manual
	m.manual = false
	if event.err != nil {
		if !errors.Is(event.err, context.Canceled) && m.issue != event.err.Error() {
			m.issue = event.err.Error()
			w.notice = "Mods · " + m.issue
		}
		return
	}
	m.issue = ""
	initial := !m.scanned
	m.scanned = true
	if w.busy == "" && !w.parallel.busy() && (w.menu == "" || w.menu == modSetup || w.menu == "Mods") {
		w.agents = event.providers
	}
	changed := !slices.EqualFunc(m.entries, event.entries, func(a, b mod.Entry) bool {
		return a.CLI == b.CLI && a.SchemaVersion == b.SchemaVersion &&
			a.ID == b.ID && a.Menu == b.Menu && a.Path == b.Path && a.Digest == b.Digest && a.Problem == b.Problem && a.Disabled == b.Disabled && a.ChatEnabled == b.ChatEnabled &&
			slices.EqualFunc(a.Bindings, b.Bindings, func(x, y mod.Binding) bool {
				return x.Provider == y.Provider && x.Digest == y.Digest && x.Problem == y.Problem && x.ObservedDigest == y.ObservedDigest
			})
	})
	if !changed && !manual && slices.Equal(event.roots, m.roots) {
		w.reconcileStatusForms()
		return
	}
	restoreChoice := w.keepModChoice()
	previous := m.catalogIndex().byPath
	for _, e := range event.entries {
		idx, found := previous[e.Path]
		if !found {
			idx = -1
		}
		if idx == -1 || m.entries[idx].ID != e.ID || m.entries[idx].Digest != e.Digest || m.entries[idx].Disabled != e.Disabled || m.entries[idx].Problem != e.Problem {
			if e.Problem != "" {
				w.notice = "Mod paused · " + e.Problem
			} else if !e.Disabled {
				if manual && idx >= 0 && m.openID == e.ID {
					w.followModRename(m.entries[idx].ID, e)
				}
				w.reconcileForm(e)
				if e.CLI && idx < 0 && w.menu != modSetup && !initial {
					w.notice = "Mod ready · " + e.Name + " · F9 for details"
				}
				if idx >= 0 {
					w.notice = "Reloaded · " + e.Name
				}
			}
		}
		for _, binding := range e.Bindings {
			if binding.Problem == "" {
				continue
			}
			if idx < 0 || !slices.ContainsFunc(m.entries[idx].Bindings, func(b mod.Binding) bool { return b.Provider == binding.Provider && b.Problem == binding.Problem }) {
				w.notice = e.Name + " · " + agentLabel(binding.Provider) + " paused · F9 to manage"
				break
			}
		}
	}
	m.entries = event.entries
	m.index = modIndex{}
	w.reconcileStatusForms()
	for id, f := range m.forms {
		if entry := w.modNamed(id); entry == nil || entry.Path != f.path || entry.Disabled {
			delete(m.forms, id)
		}
	}
	m.roots = event.roots
	w.modTools()
	m.activity = slices.Clone(m.progress)
	restoreChoice()
	if manual && w.menu == modSetup && m.openID != "" {
		if e := w.modNamed(m.openID); e != nil && !e.Disabled && e.Problem == "" && m.openTarget.matches(e) {
			if origin != nil {
				if !w.revisionCurrent(origin, e) {
					w.notice = "Saved dashboard or pane changed · F9 for details"
					return
				}
				w.menuAt("")
				w.notice = "Updated · " + e.Name
				return
			}
			if m.reviewPane != "" {
				slot, ok := contribution(m.reviewPane)
				if !ok || !slot.Accepts(e.SchemaVersion) || !e.Current() || !w.openPaneChoices(slot, slot.bindingFor(e)) {
					w.notice = "Mod saved · Reopen pane choices in Settings"
				}
				return
			}
			w.openMod(e.ID)
			if w.active().Mod == e.ID {
				w.notice = "Ready · " + e.Menu + " → " + e.Name + " · Ctrl+E to edit"
			}
			return
		}
		w.notice = "Saved Mod unavailable or changed · F9 for details"
	}
}
func (w *workspace) showNewPlugin(p mod.Progress) bool {
	if p.Step == 1 {
		w.mods.plugin = strings.HasSuffix(p.Path, ".plugin.json") || strings.HasSuffix(p.Path, ".ferro-mod.json")
	}
	if !w.mods.plugin || (!p.Writing && (p.Step != 1 || !w.mods.scanned)) {
		return false
	}
	if w.menu != "" || w.confirm != nil || w.busy != "" || w.parallel.busy() || w.pasting || w.pointer.drag != nil || w.draft.text() != "" {
		return false
	}
	if w.active().Pane == "mod" || w.active().Pane == "agent" {
		return false
	}
	return p.Writing || !slices.ContainsFunc(w.mods.entries, func(e mod.Entry) bool { return e.Path == p.Path })
}
func (w *workspace) modActivityKey(k *tcell.EventKey) {
	if w.menu == dashboardInspector {
		info := &w.mods.inspection
		last := max(0, len(info.parts)-1)
		switch k.Key() {
		case tcell.KeyHome:
			info.selected = 0
		case tcell.KeyEnd:
			info.selected = last
		case tcell.KeyDown:
			info.selected = min(last, info.selected+1)
		case tcell.KeyUp:
			info.selected = max(0, info.selected-1)
		case tcell.KeyPgDn:
			info.selected = min(last, info.selected+max(1, info.page))
		case tcell.KeyPgUp:
			info.selected = max(0, info.selected-max(1, info.page))
		case tcell.KeyCtrlC:
			w.menuAt(w.mods.inspection.back)
			return
		case tcell.KeyEscape, tcell.KeyEnter:
			w.dismissMenuTo(w.mods.inspection.back)
			return
		case tcell.KeyRune:
			switch k.Rune() {
			case 'a':
				w.askOutline()
			case '/':
				w.stageOutlineRemoval()
			}
		}
		return
	}
	if w.menu == modProblem {
		switch k.Key() {
		case tcell.KeyEnter, tcell.KeyEscape, tcell.KeyCtrlC:
			w.menuAt(modDetailMenu)
			return
		case tcell.KeyRune:
			return
		}
	}
	switch k.Key() {
	case tcell.KeyEnter, tcell.KeyEscape:
		w.menuAt("")
		if w.mods.manual {
			w.notice = "Loading Mods in background"
		}
	case tcell.KeyCtrlC:
		if w.mods.manual {
			w.mods.stop()
			w.mods.manual = false
			w.mods.activity = w.mods.progress
			w.mods.paused = true
			w.mods.issue = "Scanning paused · r to resume"
		}
	case tcell.KeyDown:
		w.scroll++
	case tcell.KeyUp:
		w.scroll = max(0, w.scroll-1)
	case tcell.KeyPgDn, tcell.KeyPgUp:
		w.page(k.Key())
	case tcell.KeyRune:
		switch k.Rune() {
		case 'd':
			w.mods.details = !w.mods.details
			w.scroll = 0
		case 'r':
			w.beginModScan("", true)
		}
	}
}
func (w *workspace) drawModActivity(p painter, r rect) {
	m := &w.mods
	summary := fmt.Sprintf("%d registered", len(m.entries))
	if m.manual {
		summary = "Checking installed providers…"
	} else if m.issue != "" {
		summary = m.issue
	}
	var rows []line
	add := func(v, fg string, strong bool) {
		for _, txt := range wrap(v, r.w-4) {
			rows = append(rows, line{txt, fg, strong})
		}
	}
	steps := m.activity
	if m.manual {
		steps = m.progress
	}
	if len(steps) > 0 {
		for _, s := range steps {
			step := s.Message
			if s.Total > 0 {
				step = fmt.Sprintf("%d / %d   %s", s.Step, s.Total, s.Message)
			}
			if s.Provider != "" {
				step += " · " + agentLabel(s.Provider)
			}
			add(step, p.Text, false)
			if m.details && s.Path != "" {
				add(s.Path, p.Muted, false)
			}
		}
	}
	if !m.manual {
		for _, e := range m.entries {
			name := e.Name
			if name == "" {
				name = filepath.Base(e.Path)
			}
			add(name, p.Text, true)
			if e.ChatEnabled {
				add("Enabled in Chat", p.Muted, false)
			}
			if m.details {
				add(e.Path, p.Muted, false)
				for _, cmd := range e.Commands {
					if cmd.Action == "exec" {
						add(cmd.Label+" · Approval required for "+cmd.Program, p.Muted, false)
					}
				}
			}
			switch {
			case e.Problem != "":
				add(e.Problem, p.Warning, false)
			case e.Disabled:
				add("Disabled", p.Muted, false)
			case len(e.Bindings) == 0:
				add("Available offline", p.Muted, false)
			default:
				for _, b := range e.Bindings {
					if b.Problem != "" {
						issue := "Binding unavailable"
						if b.ObservedDigest != "" {
							issue = b.Problem
						}
						add(agentLabel(b.Provider)+" · "+issue+" · F9 → Manage "+name, p.Warning, false)
						if m.details && issue != b.Problem {
							add(b.Problem, p.Muted, false)
						}
					} else {
						add(agentLabel(b.Provider)+" · Available through "+b.Route, p.Good, false)
					}
					if m.details {
						add(b.Path, p.Muted, false)
					}
				}
			}
			rows = append(rows, line{})
		}
	}
	p.line(r, 0, "Mod activity", p.Text, p.Canvas, true)
	p.line(r, 1, summary, p.Muted, p.Canvas, false)
	w.scroll = p.lines(rect{r.x, r.y + 3, r.w, r.h - 3}, rows, w.scroll, m.manual)
}
