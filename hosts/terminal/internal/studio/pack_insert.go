package studio

import (
	"regexp"
	"strings"

	"github.com/gdamore/tcell/v2"
)

const packInsertMenu = "Insert pack template"

var allPackStart = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+all\s+pack\s+templates?\b`)
var allPackTabs = regexp.MustCompile(`(?i)^(?:please +)?add +all +pack +templates +as +tabs\.?$`)

func (w *workspace) choosePackInsert(instruction string) bool {
	text := strings.TrimSpace(instruction)
	all := allPackStart.MatchString(text)
	if !all && !strings.EqualFold(strings.TrimSuffix(text, "."), "Add pack template") {
		return false
	}
	b := &w.mods.builder
	if !b.fromPack {
		w.notice = "Open a file with multiple dashboard templates first"
		return true
	}
	if all {
		if !allPackTabs.MatchString(text) {
			w.notice = "Try “Add all pack templates as tabs”"
			return true
		}
		if err := b.history.AddPackTabs(b.sections, b.packTitle); err != nil {
			w.notice = err.Error()
			return true
		}
		next, _ := b.history.Current()
		b.recordRevision(next)
		b.preview.selectRootTab(len(rootTabs(next)) - 1)
		return true
	}
	w.menuAt(packInsertMenu)
	for _, title := range b.sections.Titles() {
		w.mods.library = append(w.mods.library, libraryRef{name: title})
	}
	w.mods.libraryChoice = func(ref libraryRef) { w.insertPackTemplate(ref.name, false) }
	return true
}

func (w *workspace) packInsertKey(k *tcell.EventKey) {
	w.notice = ""
	switch k.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		w.menuAt(builderMenu)
	case tcell.KeyTab:
		rows := w.options()
		if w.choice >= 0 && w.choice < len(rows) {
			w.insertPackTemplate(rows[w.choice].label, true)
		}
	default:
		w.menuKey(k)
	}
}

func (w *workspace) insertPackTemplate(title string, asTab bool) {
	b := &w.mods.builder
	insert, kind := b.history.AddPackSection, "section"
	if asTab {
		insert, kind = b.history.AddPackTab, "tab"
	}
	if err := insert(b.sections, title); err != nil {
		w.notice = err.Error()
		return
	}
	next, _ := b.history.Current()
	b.instruction.set("Add " + title + " as a " + kind)
	b.recordRevision(next)
	if asTab {
		b.preview.selectRootTab(len(next.View[0].Children) - 1)
	}
	w.menuAt(builderMenu)
}
