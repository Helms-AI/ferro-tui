package studio

// Direct local context expires with its source revision. A completed agent
// handoff is a separate, explicitly reviewed snapshot of the original exchange.
type localContext struct {
	modID    string
	result   *modResult
	kind     string
	revision uint64
}

func (w *workspace) localContextFor(kind string) (localContext, bool) {
	var l localContext
	switch kind {
	case "chat":
		if w.attachment != "" {
			l = w.chat.local
		}
	case "mod":
		id := w.active().Mod
		if f, e := w.mods.forms[id], w.modNamed(id); f != nil && e != nil {
			f.refreshTemplate(e)
			l = localContext{kind: kind, modID: id, result: f.provenance}
		}
	case "output":
		if r := w.runs.displayed; r != nil && r.modID != "" {
			if w.staleReport(*r) {
				w.notice = "Stale Mod result · Run the action again"
				return l, false
			}
			l = localContext{kind: "mod", modID: r.modID, result: w.mods.forms[r.modID].provenance}
		} else if r != nil && r.projectResult() {
			l = localContext{kind: kind, revision: r.revision}
		}
	case "source":
		selected := ""
		if w.file < len(w.files) {
			selected = w.files[w.file]
		}
		if w.active().Pane == "source" && w.active().local().pinned != "" {
			selected = w.active().local().pinned
		}
		w.refreshSources()
		if selected != "" {
			if _, ok := w.runs.sources[selected]; !ok {
				w.notice = "Source removed · Select a file"
				return l, false
			}
		}
		return localContext{kind: kind, revision: w.runs.revision}, true
	}
	return l, w.currentLocal(l)
}

func (w *workspace) currentLocal(l localContext) bool {
	if l.kind == "" {
		return true
	}
	if l.kind == "mod" {
		e, f := w.modNamed(l.modID), w.mods.forms[l.modID]
		if e == nil || f == nil || !e.Supports(w.provider().ID) || f.provenance != l.result {
			w.notice = "Stale Mod result · Attach it again"
			return false
		}
		if l.result == nil {
			return true
		}
		if f.renderID == "" {
			w.refreshSources()
		}
		if msg := f.staleResult(w.runs.revision); msg != "" {
			w.notice = msg
			return false
		}
		if _, err := e.Invoke(w.provider().ID, l.result.command, l.result.fields); err != nil {
			w.notice = err.Error()
			return false
		}
		return true
	}
	w.refreshSources()
	if l.revision == w.runs.revision {
		return true
	}
	w.notice = staleCheck
	if l.kind == "source" {
		w.notice = "Source changed · Attach it again"
	}
	return false
}

func (w *workspace) attachLocal(name, body string, l localContext) {
	w.attachText(name, body)
	if body != "" {
		w.chat.local = l
	}
}

func (w *workspace) currentAttachment() bool {
	return w.attachment == "" || w.currentLocal(w.chat.local)
}
