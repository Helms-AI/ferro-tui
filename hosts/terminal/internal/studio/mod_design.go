package studio

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const designTemplate = 3

var designPrompt = formDesignInstructions(mod.FormCapabilities())

type designStage uint8

const (
	designIdle designStage = iota
	designEditing
	designPreviewing
	designWorking
)

type modDesign struct {
	stage    designStage
	request  agent.Request
	cancel   context.CancelFunc
	replies  chan designReply
	proposal mod.Manifest
}
type designReply struct {
	proposal mod.Manifest
	err      error
}

func (d *modDesign) stop() {
	if d.cancel != nil {
		d.cancel()
	}
	d.cancel, d.replies = nil, nil
	d.stage = designIdle
}

func decodeModDesign(source string) (mod.Manifest, error) {
	return mod.DecodeFormDesign(source)
}

func (w *workspace) sendModDesign() {
	d := &w.mods.wizard.design
	if d.request.Provider != w.provider() || d.request.Provider.ID == "" {
		w.notice = "Agent changed · Review the description"
		d.stage = designEditing
		return
	}
	stream := w.parallel.stream
	if stream == nil {
		stream = agent.Stream
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	replies := make(chan designReply, 1)
	d.stage, d.cancel, d.replies = designWorking, cancel, replies
	go func(req agent.Request) {
		defer cancel()
		m, err := generateDesign(ctx, req, stream)
		replies <- designReply{m, err}
	}(d.request)
}

func generateDesign(ctx context.Context, req agent.Request, stream agentStream) (mod.Manifest, error) {
	dir, err := os.MkdirTemp("", "ferro-mod-design-")
	if err != nil {
		return mod.Manifest{}, errors.New("Cannot prepare design workspace")
	}
	defer os.RemoveAll(dir)
	req.Dir = dir
	var out strings.Builder
	oversized := false
	err = stream(ctx, req, func(chunk string) {
		if oversized || len(chunk) > (16<<10)-out.Len() {
			oversized = true
			return
		}
		out.WriteString(chunk)
	})
	if err != nil || ctx.Err() != nil {
		return mod.Manifest{}, errors.New("No design · Check agent and retry")
	}
	if oversized {
		return mod.Manifest{}, errors.New("Form exceeds 16 KiB · Try a smaller design")
	}
	return decodeModDesign(out.String())
}
func (w *workspace) receiveModDesign(reply designReply) {
	z := &w.mods.wizard
	if z.design.stage != designWorking || w.menu != wizardMenu {
		return
	}
	z.design.stop()
	if reply.err != nil {
		z.design.stage = designEditing
		w.notice = reply.err.Error()
		return
	}
	z.design.proposal = reply.proposal
	w.wizardStep(2)
}

func (w *workspace) designFooter() string {
	if z := w.mods.wizard; z.step == 5 && z.design.stage == designIdle {
		toggle := "Tab JSON"
		if z.showJSON {
			toggle = "Tab Back"
		}
		if z.fromBuilder {
			if w.dependencyWarning() != "" {
				return toggle + "  ^E Edit  Esc Preview"
			}
			return "Enter Keep  " + toggle + "  ^E Edit  Esc"
		}
		return "Enter Create  " + toggle + "  ↑↓  Esc Back"
	}
	switch w.mods.wizard.design.stage {
	case designEditing:
		return "Enter Preview  Ctrl+U Clear  Esc Back"
	case designPreviewing:
		return "Enter Send   PgDn More   Esc Edit"
	case designWorking:
		return "Esc Cancel"
	}

	return ""
}
func (w *workspace) designKey(k *tcell.EventKey) {
	z := &w.mods.wizard
	d := &z.design
	key := k.Key()
	if key == tcell.KeyEscape || key == tcell.KeyBacktab {
		if d.stage == designEditing {
			z.description = w.query.text()
			d.stop()
			w.wizardStep(1)
		} else {
			d.stop()
			d.stage = designEditing
			w.scroll = 0
		}
		return
	}
	switch d.stage {
	case designEditing:
		if key != tcell.KeyEnter {
			w.query.edit(k)
			return
		}
		z.description = strings.TrimSpace(w.query.text())
		if z.description == "" || len(z.description) > 4096 || clean(z.description) != z.description {
			w.notice = "Use one line, up to 4 KiB"
			return
		}
		provider := w.provider()
		req := agent.Request{Provider: provider, Prompt: designPrompt + z.description, Model: w.prefs.Models[provider.ID]}
		req.Effort = w.prefs.requestEffort(provider.ID)
		d.request = req
		d.stage = designPreviewing
		w.scroll = 0
	case designPreviewing:
		switch key {
		case tcell.KeyEnter:
			w.sendModDesign()
		case tcell.KeyPgDn, tcell.KeyPgUp:
			w.pageDesign(key)
		case tcell.KeyUp:
			w.scroll = max(0, w.scroll-1)
		case tcell.KeyDown:
			w.scroll++
		}
	}
}

func (w *workspace) drawDesign(p painter, r rect) {
	d := &w.mods.wizard.design
	switch d.stage {
	case designEditing:
		p.line(r, 2, "Design with "+w.agentName(), p.Good, p.Canvas, true)
		p.entry(rect{r.x, r.y + 4, r.w, 1}, "Describe", w.query, "What should it show?", true)
		for i, s := range wrap("Edit the request. You can review exactly what will be sent.", r.w-4) {
			p.line(r, 6+i, s, p.Muted, p.Canvas, false)
		}
	case designPreviewing:
		p.line(r, 2, "Send to "+d.request.Provider.Name+"?", p.Good, p.Canvas, true)
		w.designLines(p, r, d.request.Prompt)
	case designWorking:
		p.line(r, 2, d.request.Provider.Name+" is designing the form…", p.Good, p.Canvas, true)
		p.line(r, 4, "Waiting for a valid proposal.", p.Muted, p.Canvas, false)
	}
}

func (w *workspace) designLines(p painter, r rect, source string) {
	// Three header rows precede the body. Repeat its last line on the next page.
	w.mods.designPageRows = max(1, r.h-4)
	var rows []line
	for _, part := range wrap(source, r.w-4) {
		rows = append(rows, line{part, p.Text, false})
	}
	w.scroll = p.lines(rect{r.x, r.y + 3, r.w, r.h - 3}, rows, w.scroll, false)
}

func (w *workspace) pageDesign(key tcell.Key) {
	delta := max(1, w.mods.designPageRows)
	if key == tcell.KeyPgUp {
		delta = -delta
	}
	w.scroll = max(0, w.scroll+delta)
}
