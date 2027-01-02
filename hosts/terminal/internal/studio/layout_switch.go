package studio

// Named layouts omit Status answers. Check hidden leaves too, even when
// the user has not yet rendered a preview to compare against.
func (w *workspace) hasPrivateStatusWork() bool {
	for _, n := range w.layout.leaves() {
		if n.state == nil || n.state.statusForm == nil {
			continue
		}
		e := w.boundForm(n)
		f := w.paintedStatusForm(n, e)
		if f == nil || f.renderID != "" {
			return true
		}
		for _, field := range e.Fields {
			if input := f.fields[field.ID]; input == nil || input.text() != field.Initial() {
				return true
			}
		}
	}
	return false
}

func (w *workspace) switchSavedLayout(name, request string) {
	if _, ok := w.prefs.Layouts[name]; !ok {
		w.notice = "Unknown layout"
		return
	}
	open := func() {
		if _, ok := w.prefs.Layouts[name]; !ok {
			w.notice = "Unknown layout"
			return
		}
		if w.name != name {
			w.open(name)
		} else if w.menu != "" {
			w.menuAt("")
		}
		if request != "" && w.draft.text() == request {
			w.draft.set("")
		}
	}
	if name == w.name {
		open()
		return
	}
	private := w.hasPrivateStatusWork()
	switch {
	case w.name == "" && private:
		w.ask("Discard this unsaved layout and private Status form work to open "+name+"?", open)
	case w.name == "":
		w.ask("Discard this unsaved layout to open "+name+"?", open)
	case private:
		w.ask("Discard private Status form work to open "+name+"?", open)
	default:
		open()
	}
}

// Keep direct navigation from temporary views such as Review. A picker
// shortcut must honor the same discard rules as its highlighted row.
func (w *workspace) openLayoutShortcut(name string) {
	if w.menu == savedLayoutsMenu || w.layoutEdited || w.hasPrivateStatusWork() {
		w.switchSavedLayout(name, "")
		return
	}
	w.open(name)
}
