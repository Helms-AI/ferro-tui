package studio

import (
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

type contextItem struct{ label, body string }
type comparisonForm struct {
	draftReview  *draftReview
	linkedReview *workflowLinkSelection
	reviewOrigin *libraryRef
	taskBack     *taskReturn
	source       *questionSnapshot
	original     string
	roster       []agent.Provider
	local        localContext
	selected     map[string]bool
	context      contextItem
	include      bool
	diagnostic   *diagnosticContext
	excerpt      bool
}

func (w *workspace) comparisonContext() contextItem {
	if w.binding(w.active()).active() {
		return contextItem{}
	}
	switch n := w.active(); n.Pane {
	case "mod":
		return w.modContext(n.Mod)
	case "output":
		if w.hasDiagnostics() {
			d := w.diagnostics.items[w.diagnostics.selected]
			if _, err := w.relativeSource(d.File); err != nil {
				return contextItem{}
			}
			return contextItem{location(d), d.Message}
		}
		return contextItem{w.resultName, w.output}
	case "source":
		name, body := w.sourceFor(n.local())
		return contextItem{name, body}
	case "chat":
		return contextItem{w.attachmentName, w.attachment}
	}
	return contextItem{}
}
func (w *workspace) askAgents() {
	w.menuAt("")
	if len(w.agents) == 0 {
		w.notice = "No installed agents · Check PATH or Ollama model"
		return
	}
	local, ok := w.localContextFor(w.active().Pane)
	if !ok {
		return
	}
	f := comparisonForm{local: local, selected: make(map[string]bool), context: w.comparisonContext()}
	for _, p := range w.agents {
		f.selected[p.ID] = w.parallel.session(p.ID).cancel == nil
	}
	f.include = f.context.body != ""
	if f.include && w.active().Pane == "output" && w.hasDiagnostics() {
		d := w.diagnostics.items[w.diagnostics.selected]
		f.diagnostic = &diagnosticContext{item: d, excerpt: w.sourceExcerpt(d)}
	}
	w.parallel.form = f
	w.menuAt("Ask agents")
	if w.active().Pane == "chat" {
		w.query.set(w.draft.text())
	}
}

func checkbox(yes bool) string {
	if yes {
		return "[x] "
	}
	return "[ ] "
}

func (w *workspace) recipients() []option {
	f := &w.parallel.form
	rows := make([]option, 0, len(w.agents)+1)
	if f.diagnostic != nil && f.diagnostic.excerpt.body != "" {
		rows = append(rows, option{checkbox(f.excerpt) + "Source excerpt", "", func() {
			f.excerpt = !f.excerpt
			if f.excerpt {
				f.include = true
			}
		}})
	}
	for _, p := range w.agents {
		detail := ""
		if w.parallel.session(p.ID).cancel != nil {
			detail = "Working"
		}
		rows = append(rows, option{checkbox(f.selected[p.ID]) + p.Name, detail, func() { f.selected[p.ID] = !f.selected[p.ID] }})
	}
	if f.context.body != "" {
		rows = append(rows, option{checkbox(f.include) + f.context.label, "Context", func() {
			f.include = !f.include
			if !f.include {
				f.excerpt = false
			}
		}})
	}
	return rows
}
func (w *workspace) drawQuestion(p painter, r rect) {
	rows := w.recipients()
	p.line(r, 1, "Read only · No prior messages", p.Muted, p.Canvas, false)
	list := rect{r.x, r.y + 2, r.w, len(rows)}
	p.list(list, rows, w.choice-1, w.choice != 0)
	input := rect{r.x, list.y + list.h, r.w, r.h - 2 - list.h}
	p.paintInput(input, &w.query, "Message", "Ask selected agents…", w.choice == 0, input.h, anchorTop)
}
func (w *workspace) questionClick(r rect, x, y int) {
	if x < r.x || x >= r.x+r.w || y < r.y+2 || y >= r.y+r.h {
		return
	}
	rows := w.recipients()
	i := y - r.y - 2
	if i < len(rows) {
		w.choice = i + 1
		rows[i].choose()
	} else {
		w.choice = 0
	}
}
func (w *workspace) questionKey(k *tcell.EventKey) {
	rows := w.recipients()
	key := k.Key()
	switch {
	case key == tcell.KeyEnter && k.Modifiers()&tcell.ModAlt == 0:
		w.previewQuestion()
	case key == tcell.KeyTab || w.choice != 0 && key == tcell.KeyDown:
		w.choice = (w.choice + 1) % (len(rows) + 1)
	case key == tcell.KeyBacktab || w.choice != 0 && key == tcell.KeyUp:
		w.choice = (w.choice + len(rows)) % (len(rows) + 1)
	case w.choice != 0:
		if key == tcell.KeyRune && k.Rune() == ' ' {
			rows[w.choice-1].choose()
		}
	case key == tcell.KeyCtrlN || key == tcell.KeyEnter || key == tcell.KeyRune && k.Rune() == 'm' && k.Modifiers() == tcell.ModCtrl|tcell.ModAlt:
		if !w.query.insert('\n') {
			w.notice = "Message limit · 16,384 characters"
		}
	case key == tcell.KeyUp:
		w.query.vertical(-1)
	case key == tcell.KeyDown:
		w.query.vertical(1)
	default:
		w.query.edit(k)
	}
}
func (w *workspace) previewQuestion() {
	f := w.parallel.form
	if !w.currentQuestionSource(f) {
		return
	}
	if f.roster != nil && !slices.Equal(f.roster, w.agents) {
		w.notice = "Agents changed · reopen the question"
		return
	}
	q := sideRequest{text: w.query.text(), isolated: true, reviewOrigin: f.reviewOrigin}
	if strings.TrimSpace(q.text) == "" {
		w.notice = "Enter a question"
		w.choice = 0
		return
	}
	if f.include {
		q.context = f.context
		q.source = f.source
		q.diagnostic = f.diagnostic
		if f.excerpt {
			src := f.diagnostic.excerpt
			q.context.body += "\n\nSource · " + src.label + "\n" + src.body
		}
	}
	var selected []agent.Provider
	var names []string
	for _, p := range w.agents {
		if !f.selected[p.ID] {
			continue
		}
		if w.parallel.session(p.ID).cancel != nil {
			w.notice = p.Name + " is working · Deselect or wait"
			return
		}
		selected = append(selected, p)
		names = append(names, p.Name)
	}
	if len(selected) == 0 {
		w.notice = "Select at least one agent"
		return
	}
	var selectedStamps map[string]sourceStamp
	if w.active().Pane == "chat" && !w.binding(w.active()).active() {
		selectedStamps = w.chat.files
	}
	files, ok := w.resolveFiles(q.text, selectedStamps)
	if !ok {
		return
	}
	q.files = files
	w.reviewRequest(strings.Join(names, ", "), q.prompt(nil), files, selectedStamps, func() {
		if !w.currentQuestionSource(f) || f.include && !w.currentLocal(f.local) {
			return
		}
		if f.roster != nil {
			if !slices.Equal(f.roster, w.agents) || !w.comparisonAvailable(f) {
				w.notice = "Agents changed · reopen the question"
				return
			}
			for _, p := range selected {
				if w.parallel.session(p.ID).cancel != nil {
					w.notice = "Agent busy · review recipients again"
					return
				}
			}
			if f.original != "" && w.draft.text() == f.original {
				w.draft.set("")
			}
		}
		if f.draftReview != nil {
			w.parallel.form = comparisonForm{}
			w.menuAt(builderMenu)
			w.mods.builder.results = &draftReviewResults{recipients: selected}
		} else {
			w.compareProviders(selected)
		}
		if len(selected) > 1 {
			q.batch = &comparisonBatch{}
			for _, p := range selected {
				q.batch.recipients = append(q.batch.recipients, p.ID)
			}
		}
		for _, p := range selected {
			w.launchSide(p, q)
		}
		w.notice = "" // The focused pane shows cancellation only while it is running.
	})
}
func (w *workspace) stageAgentReply() {
	id := w.active().Agent
	s := w.parallel.session(id)
	if s.cancel != nil || s.failed != nil || len(s.history) == 0 || s.history[len(s.history)-1].incomplete || s.history[len(s.history)-1].who != agentLabel(id) {
		w.notice = "No completed reply to attach"
		return
	}
	body := s.history[len(s.history)-1].body
	if s.shared.diagnostic != nil {
		w.previewHandoff(id, body, s.shared.question, s.shared.diagnostic)
		return
	}
	w.stageReply(contextItem{label: agentLabel(id) + " answer", body: body}, nil)
}

func (w *workspace) retrySide() {
	s := w.parallel.session(w.active().Agent)
	if s.cancel != nil || s.failed == nil {
		w.notice = "No interrupted request"
		return
	}
	q := *s.failed
	restore := func() {
		s.draft.set(q.text)
		s.retry = &q
		s.fileStamps = fileStamps(q.files)
		s.failed = nil
		w.notice = "Restored · Enter to send"
	}
	if s.draft.text() != "" || s.retry != nil {
		w.ask("Replace this agent’s draft with the interrupted request?", restore)
		return
	}
	restore()
}

// A dashboard can open the host composer but never supply question text,
// recipients or context. Preserve any draft in the separate Chat pane.
func (w *workspace) openDashboardQuestion() {
	if !w.canAskAgents() {
		w.notice = "Open a standalone dashboard with the built-in Comparison pane"
		return
	}
	selected, err := w.questionTargets(nil)
	if err != nil {
		w.notice = err.Error()
		return
	}
	w.parallel.form = comparisonForm{selected: selected, roster: slices.Clone(w.agents)}
	w.menuAt("Ask agents")
}
