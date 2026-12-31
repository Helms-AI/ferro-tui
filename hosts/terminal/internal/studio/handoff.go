package studio

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

// This immutable snapshot belongs to one comparison. No later selection
// or file change can add text to a follow-up, retry or staged handoff.
type diagnosticContext struct {
	item    runner.Diagnostic
	excerpt contextItem
}

func (w *workspace) sourceExcerpt(d runner.Diagnostic) contextItem {
	name, err := w.diagnosticSource(d.File)
	if err != nil || d.Line < 1 {
		return contextItem{}
	}
	body, err := w.readSource(name)
	if err != nil || len(body) > 65536 {
		return contextItem{}
	}
	lines := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	if d.Line > len(lines) {
		return contextItem{}
	}
	first, last := max(1, d.Line-2), min(len(lines), d.Line+2)
	text := strings.Join(lines[first-1:last], "\n")
	// Never stage a fragment of an oversized line or invisible terminal data.
	if len(text) > 2048 || !utf8.ValidString(text) || strings.IndexFunc(text, func(r rune) bool {
		return unicode.Is(unicode.Bidi_Control, r) || (unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r')
	}) >= 0 {
		return contextItem{}
	}
	return contextItem{label: fmt.Sprintf("%s · lines %d–%d", name, first, last), body: strings.Clone(text)}
}

func isAgentAttachment(label string) bool {
	return strings.HasSuffix(label, " answer") || strings.HasSuffix(label, " review context")
}

func snapshotLabel(name string, cols int) string {
	const action = "Esc to detach"
	label := "Snapshot · " + name + " · " + action
	if width(label) <= cols {
		return label
	}
	if room := cols - width(" · "+action); room >= 10 {
		return fit(name, room) + " · " + action
	}
	return action
}

type handoffPart struct {
	label, body string
	include     bool
}

type chatHandoff struct {
	agent  string
	parts  []handoffPart
	target runner.Diagnostic
	page   int
}

func (w *workspace) previewHandoff(id, answer, question string, diagnostic *diagnosticContext) {
	d := diagnostic.item
	h := chatHandoff{
		agent: agentLabel(id), target: d,
		parts: []handoffPart{
			{label: "Answer", body: answer, include: true},
			{label: "Original question", body: "Original question\n" + question, include: true},
			{label: "Diagnostic", body: "Diagnostic · " + location(d) + "\n" + d.Message, include: true},
		},
	}
	if source := diagnostic.excerpt; source.body != "" {
		h.parts = append(h.parts, handoffPart{label: "Source excerpt", body: "Source · " + source.label + "\n" + source.body})
	}
	w.parallel.handoff = h
	w.menuAt("Stage in Chat")
}

func (h chatHandoff) attachment() contextItem {
	label := h.agent + " answer"
	if !h.parts[0].include {
		label = h.agent + " review context"
	}
	var body []string
	for _, part := range h.parts {
		if part.include {
			body = append(body, part.body)
		}
	}
	return contextItem{label: label, body: strings.Join(body, "\n\n")}
}

func (w *workspace) drawHandoff(p painter, r rect) {
	h := &w.parallel.handoff
	item := h.attachment()
	p.line(r, 1, item.label+" → "+w.agentName(), p.Muted, p.Canvas, false)
	var rows []option
	for _, part := range h.parts {
		rows = append(rows, option{label: checkbox(part.include) + part.label})
	}
	p.list(rect{r.x, r.y + 2, r.w, len(rows)}, rows, w.choice, true)
	r.y += len(rows) + 2
	r.h -= len(rows) + 2
	h.page = max(1, r.h-1)
	if item.body == "" {
		p.line(r, 0, "Select at least one part", p.Warning, p.Canvas, false)
		return
	}
	var text []line
	for _, row := range wrap(item.body, r.w-4) {
		text = append(text, line{row, p.Text, false})
	}
	w.scroll = p.lines(r, text, w.scroll, false)
}

func (w *workspace) toggleHandoff(index int) {
	parts := w.parallel.handoff.parts
	if index < 0 || index >= len(parts) {
		return
	}
	w.choice, w.scroll = index, 0
	parts[index].include = !parts[index].include
}

func (w *workspace) handoffKey(k *tcell.EventKey) {
	h := &w.parallel.handoff
	count := len(h.parts)
	switch k.Key() {
	case tcell.KeyDown, tcell.KeyTab:
		w.choice = (w.choice + 1) % count
	case tcell.KeyUp, tcell.KeyBacktab:
		w.choice = (w.choice + count - 1) % count
	case tcell.KeyPgDn:
		w.scroll += max(1, h.page)
	case tcell.KeyPgUp:
		w.scroll = max(0, w.scroll-max(1, h.page))
	case tcell.KeyRune:
		if k.Rune() == ' ' {
			w.toggleHandoff(w.choice)
		}
	case tcell.KeyEnter:
		item := h.attachment()
		if item.body == "" {
			w.notice = "Select at least one part"
			return
		}
		target := h.target
		w.stageReply(item, &target)
	}
}

func (w *workspace) stageReply(item contextItem, target *runner.Diagnostic) {
	stage := func() {
		w.attachText(item.label, item.body)
		w.chat.attached = target
		w.chat.staged = true
		w.notice = item.label + " staged in Chat · " + w.agentName() + " · Esc to remove"
	}
	if existing := w.nextChatAttempt().item; existing.body != "" {
		w.ask("Replace "+existing.label+" with the "+item.label+" in Chat?", stage)
		return
	}
	stage()
}
