package studio

import (
	"strconv"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func (w *workspace) applyDashboardTask(text string) bool {
	b := &w.mods.builder
	if b.preview.entry.SchemaVersion != 2 {
		return false
	}
	edit, title, matched, err := requestedDashboardTask(text)
	if !matched {
		return false
	}
	if err == nil {
		w.previewTaskChange(edit, title)
		return true
	}
	w.notice = err.Error()
	return true
}

func (w *workspace) previewTaskChange(edit mod.TaskEdit, title string) bool {
	b := &w.mods.builder
	err := b.history.EditDashboardTask(edit, title)
	if err != nil {
		w.notice = err.Error()
		return false
	}
	next, _ := b.history.Current()
	b.recordRevision(next)
	if status := b.revealTask(next, title); status != "" {
		b.turns[len(b.turns)-1].result = "Task · " + status
	}
	return true
}

func (b *modBuilder) revealTask(next mod.Manifest, title string) string {
	d := &b.preview.dashboard
	if d.tabs == nil {
		d.tabs = make(map[string]int)
	}
	status := d.locateTask(next.View, "", title)
	if status != "" {
		d.selected = ""
		d.taskTitle = title
	}
	return status
}

// Reveal the changed task even if its table is inside a hidden tab.
func (d *dashboardView) locateTask(view []mod.Component, parent, title string) string {
	for i, c := range view {
		id := parent + "/" + strconv.Itoa(i)
		if c.Kind == "table" && c.Label == "Tasks" {
			for _, row := range c.Rows {
				if len(row) == 2 && sameTask(row[0], title) {
					return row[1]
				}
			}
		}
		if c.Kind == "tabs" {
			for j, group := range c.Children {
				if status := d.locateTask(group.Children, id+"/"+strconv.Itoa(j), title); status != "" {
					d.tabs[id] = j
					return status
				}
			}
		} else if status := d.locateTask(c.Children, id, title); status != "" {
			return status
		}
	}
	return ""
}

// Match the catalog's case and space normalization for task titles.
func sameTask(a, b string) bool {
	return strings.ToLower(strings.TrimSpace(a)) == strings.ToLower(strings.TrimSpace(b))
}
