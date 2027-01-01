package studio

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

const modGroupMenu = "Mod menu"
const modDetailMenu = "Manage Mod"

func (w *workspace) modGroups() []string {
	return w.mods.catalogIndex().groups
}
func (w *workspace) openGroup(name string) { w.mods.group = name; w.menuAt(modGroupMenu) }
func (w *workspace) header(cols int) []headerTab {
	tabs := headerTabs(cols)
	if cols < 121 {
		return tabs
	}
	last := tabs[len(tabs)-1]
	x := last.x + len(last.label) + 3
	for i, name := range w.modGroups() {
		label := fmt.Sprintf("F%d %s", i+10, name)
		if i == 3 || x+width(label)+16 > cols {
			break
		}
		tabs = append(tabs, headerTab{x, tcell.KeyF10 + tcell.Key(i), name, label})
		x += width(label) + 3
	}
	return tabs
}
func placeMod[T option | runner.Command](items []T, e mod.Entry, add T, label func(T) string) []T {
	for i, t := range items {
		if e.Before != "" && label(t) == e.Before {
			return slices.Insert(items, i, add)
		}
		if e.After != "" && label(t) == e.After {
			return slices.Insert(items, i+1, add)
		}
	}
	return append(items, add)
}
func (w *workspace) modTools() {
	selected := w.commands[w.tool].ID
	w.commands = slices.DeleteFunc(w.commands, func(c runner.Command) bool {
		if c.Risk == "mod" {
			delete(w.ready, c.ID)
			return true
		}
		return false
	})
	for _, e := range w.mods.entries {
		if e.Disabled || e.Problem != "" || e.Menu != "Tools" {
			continue
		}
		c := runner.Command{ID: "mod." + e.ID, Label: e.Name, Risk: "mod", Program: "Mod", Detail: "Open " + e.Name + " in a pane"}
		w.commands = placeMod(w.commands, e, c, func(c runner.Command) string { return c.Label })
		w.ready[c.ID] = true
	}
	w.tool = max(0, slices.IndexFunc(w.commands, func(c runner.Command) bool { return c.ID == selected }))
}
func (w *workspace) includeMods(rows []option) []option {
	add := func(name, detail string, fn func()) { rows = append(rows, option{name, detail, fn}) }
	switch w.menu {
	case "Mods":
		add("Load from folder", "One Mod", func() { w.modLocation("Mod folder", w.modCatalog().Register) })
		add("Add directory", "Watch for Mods", func() { w.modLocation("Directory", w.modCatalog().AddRoot) })
		add("Rescan", "Providers and Mods", func() { w.beginModScan("", true) })
		add(modSetup, "Details", func() { w.mods.details = false; w.menuAt(modSetup) })
		for _, dir := range w.mods.roots {
			add("Stop watching "+filepath.Base(dir), dir, func() {
				w.ask("Stop watching "+dir+"? Files will stay on disk.", func() { w.modChanged(w.modCatalog().RemoveRoot(dir)) })
			})
		}
	case modDetailMenu:
		return w.modActions()
	case "Settings", "Commands", "Agents", "Layout", "Choose pane", modGroupMenu:
	default:
		return rows
	}
	if w.menu == "Mods" || w.menu == "Commands" {
		for _, name := range w.modGroups() {
			add(name, "Menu", func() { w.openGroup(name) })
		}
	}
	menu := w.menu
	if menu == modGroupMenu {
		menu = w.mods.group
	}
	for _, e := range w.mods.entries {
		if e.Problem != "" || e.Disabled {
			continue
		}
		fn := func() { w.openMod(e.ID) }
		if w.menu == "Choose pane" {
			fn = func() { *w.active() = node{Pane: "mod", Mod: e.ID}; w.menuAt(""); w.remember() }
		}
		if menu == e.Menu {
			rows = placeMod(rows, e, option{e.Name, "Mod", fn}, func(o option) string { return o.label })
		} else if w.menu == "Commands" && e.Menu != "Tools" {
			add("Open "+e.Name, "Mod", fn)
		}
		if w.menu == "Commands" && !e.CLI {
			add("Edit "+e.Name, "Mod", func() { w.editMod(e) })
		}
		if w.menu == "Choose pane" && menu != e.Menu {
			add(e.Name, "Mod", fn)
		}
	}
	if w.menu == "Mods" {
		counts := make(map[mod.OpenKey]int)
		for _, e := range w.mods.entries {
			if e.OpenKey.Valid() && canRevise(e) {
				counts[e.OpenKey]++
			}
		}
		for _, e := range w.mods.entries {
			name, detail := e.Name, e.Menu
			if name == "" {
				name = filepath.Base(e.Path)
			}
			if e.Problem != "" {
				detail = "Paused"
			} else if e.Disabled {
				detail = "Disabled"
			} else if i := slices.IndexFunc(e.Bindings, func(b mod.Binding) bool { return b.Problem != "" }); i >= 0 {
				detail = agentLabel(e.Bindings[i].Provider) + " paused"
			} else if e.ChatEnabled {
				detail = "Chat enabled"
			}
			if e.OpenKey.Valid() && canRevise(e) {
				cue := "Alt+" + string(e.OpenKey)
				if counts[e.OpenKey] > 1 {
					cue += " conflict"
				}
				detail = cue + " · " + detail
			}
			add("Manage "+name, detail, func() { w.mods.path = e.Path; w.menuAt(modDetailMenu) })
		}
	}
	return rows
}
func (w *workspace) modLocation(label string, fn func(string) error) {
	w.field(label, func(v string) {
		if v == "" {
			w.notice = "Enter a folder"
			return
		}
		w.modChanged(fn(w.modFolder(v)))
	})
	w.query.set(w.prefs.ModDirectory)
}
func (w *workspace) modChanged(err error) {
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.beginModScan("", true)
}
func (w *workspace) modActions() []option {
	e := w.selectedMod()
	if e == nil {
		return []option{{"Back to Mods", "", func() { w.menuAt("Mods") }}}
	}
	var rows []option
	add := func(l, d string, fn func()) { rows = append(rows, option{l, d, fn}) }
	if !e.Disabled && e.Problem == "" {
		add("Open pane", e.Menu, func() { w.openMod(e.ID) })
	}
	if !e.CLI && e.Digest != "" && !e.Disabled {
		add("Edit Mod", "mod.json", func() { w.editMod(*e) })
		if canRevise(*e) && w.provider().ID != "" {
			add("Edit with Chat", e.Name, func() { w.reviseMod(*e) })
		} else if canRevise(*e) && e.SchemaVersion == 2 {
			add("Edit locally", e.Name, func() { w.reviseMod(*e) })
		}
		if canRevise(*e) && e.SchemaVersion == 2 && e.Supports(w.provider().ID) {
			add("Explain dashboard", "Outline", func() {
				current, err := w.verifiedDashboardSource(e.ID)
				if err != nil || current.Path != e.Path || current.Digest != e.Digest {
					w.notice = revisionChanged
					return
				}
				w.inspectDashboard(*current)
			})
			add("Export template", "JSON file", func() { w.exportDashboard(*e) })
			add("Copy dashboard", "New draft", func() {
				source := *e
				w.field("Name for new dashboard", func(name string) {
					w.copyDashboard(source, name)
				})
			})
		}
		if e.Problem == "" {
			add("Move menu entry", e.Menu, func() {
				w.field("Menu", func(v string) {
					m := e.Manifest
					m.Menu, m.Before, m.After = v, "", ""
					raw, err := json.MarshalIndent(m, "", "  ")
					if err == nil {
						err = w.modCatalog().Save(e.Path, e.Digest, string(raw)+"\n")
					}
					w.modChanged(err)
				})
				w.query.set(e.Menu)
			})
		}
		if e.CanRestore {
			if canRevise(*e) && e.Supports(w.provider().ID) && !w.mods.catalogIndex().duplicatePaths[e.Path] {
				if e.SchemaVersion == 2 || e.DesignCount() > 1 {
					add(designHistoryMenu, "Preview", func() { w.showDesignHistory(*e, "") })
				} else {
					add("Compare previous", "Preview", func() { w.previewPreviousWorkflow(*e) })
				}
			}
			add("Restore previous version", "", func() {
				snapshot := *e
				w.ask("Restore the previous version of "+snapshot.Name+"?\nThis replaces the whole file and turns off Chat access.\n"+snapshot.Path, func() {
					w.modChanged(w.modCatalog().RestoreReviewed(snapshot))
				})
			})
		}
	}
	if !e.Disabled && e.Problem == "" {
		if e.ChatEnabled {
			add("Disable in Chat", "", func() { w.modChanged(w.modCatalog().SetChatEnabled(e.Path, e.Digest, false)) })
		} else {
			add("Enable in Chat", "Review first", func() { w.reviewModAccess(*e) })
		}
		for _, b := range e.Bindings {
			if b.Problem == "" {
				continue
			}
			provider := agentLabel(b.Provider)
			if b.ObservedDigest == "" {
				add("Retry "+provider, "Binding unavailable", func() { w.modChanged(e.RetryBinding(b.Provider)) })
				continue
			}
			add("Repair "+provider, "Modified binding", func() {
				w.ask(bindingReview(*e, b), func() { w.modChanged(e.RepairBinding(b.Provider)) })
			})
		}
	}
	if target, ok := dependencyTarget(*e); ok {
		add("Find uses", "Dashboards", func() { w.showDashboardUsage(target) })
	}
	toggle := "Disable"
	if e.Disabled {
		toggle = "Enable"
	}
	add(toggle, "", func() { w.modChanged(w.modCatalog().SetEnabled(e.Path, e.Disabled)) })
	add("View details", filepath.Base(e.Path), func() {
		if e.Problem != "" {
			w.menuAt(modProblem)
			return
		}
		w.mods.details = true
		w.menuAt(modSetup)
	})
	add("Unregister", "Keep files", func() {
		question := "Unregister " + e.Path + "? Files will stay on disk."
		if affected := w.dashboardImpact(*e); affected != "" {
			question += "\n" + affected
		}
		w.ask(question, func() { w.modChanged(w.modCatalog().Unregister(e.Path)) })
	})
	return rows
}
func modAccessQuestion(e mod.Entry) string {
	spec := e.ChatSpec()
	var text strings.Builder
	fmt.Fprintf(&text, "Enable %q in Chat?\n\nFerro will share these names, IDs, labels, field types and choices with Chat providers you use across projects. This permission persists for this version. Each run still requires approval.\n\nMod   %q · %s\n", spec.Name, spec.Name, spec.ID)
	for _, cmd := range spec.Commands {
		fmt.Fprintf(&text, "Command   %q · %s\n", cmd.Label, cmd.ID)
	}
	for _, field := range spec.Fields {
		fmt.Fprintf(&text, "Field   %q · %s · %s\n", field.Label, field.ID, field.Kind)
		for _, choice := range field.Options {
			fmt.Fprintf(&text, "    %q\n", choice)
		}
	}
	text.WriteString("\nProgram paths, arguments, defaults and current form values stay local.")
	return text.String()
}
func (w *workspace) reviewModAccess(e mod.Entry) {
	w.ask(modAccessQuestion(e), func() { w.modChanged(w.modCatalog().SetReviewedChatEnabled(e, true)) })
	w.approval = modAccessApproval
}

func lenCells(s string) int { return width(s) }

// Keep the user's highlighted item when a watcher inserts rows above it.
func (w *workspace) keepModChoice() func() {
	switch w.menu {
	case "Mods", "Settings", "Commands", "Agents", "Layout", "Choose pane", modGroupMenu, modDetailMenu:
	default:
		return func() {}
	}
	old := w.options()
	i := w.choice
	return func() {
		next := w.options()
		w.choice = 0
		if i < 0 || i >= len(old) {
			return
		}
		for ix, o := range next {
			if o.label == old[i].label && o.detail == old[i].detail {
				w.choice = ix
				return
			}
		}
		w.mods.reselect = true
	}
}

// Resolve on the key press, never by the displayed row number. A conflict
// remains a conflict across provider switches, even if one route is offline.
func (w *workspace) openModKey(key mod.OpenKey) {
	var target *mod.Entry
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		if e.OpenKey != key || !canRevise(*e) {
			continue
		}
		if target != nil {
			w.notice = "Shortcut conflict · Change one Mod’s open_key"
			return
		}
		target = e
	}
	if target == nil {
		w.notice = "No Mod assigned to Alt+" + string(key)
		return
	}
	if w.bindingEntry(target.ID, target.Path, target.SchemaVersion) != target || !target.Current() {
		w.notice = "Mod unavailable · Rescan or check the selected agent"
		return
	}
	w.openMod(target.ID)
}
