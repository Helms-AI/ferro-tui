package studio

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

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

// Only the form description crosses the provider boundary. A saved
// field's default belongs to the local registration.
type designField struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Kind    string   `json:"kind"`
	Options []string `json:"options,omitempty"`
}

type formDesign struct {
	Title    string        `json:"title"`
	Fields   []designField `json:"fields"`
	Template string        `json:"template"`
	Button   string        `json:"button"`
}

func (d *modDesign) stop() {
	if d.cancel != nil {
		d.cancel()
	}
	d.cancel, d.replies = nil, nil
	d.stage = designIdle
}

// A valid form has only three levels of containers below the root. Reject
// duplicate JSON keys instead of merging an ambiguous proposal.
func uniqueDesign(d *json.Decoder, depth int) bool {
	if depth > 4 {
		return false
	}
	t, err := d.Token()
	if err != nil || t == nil {
		return false
	}
	switch t {
	case json.Delim('{'):
		keys := make(map[string]bool)
		for d.More() {
			k, err := d.Token()
			key, ok := k.(string)
			if err != nil || !ok || len(key) != utf8.RuneCountInString(key) || key != strings.ToLower(key) || keys[key] || !uniqueDesign(d, depth+1) {
				return false
			}
			keys[key] = true
		}
	case json.Delim('['):
		for d.More() {
			if !uniqueDesign(d, depth+1) {
				return false
			}
		}
	default:
		return true
	}
	_, err = d.Token()
	return err == nil
}

func decodeModDesign(source string) (mod.Manifest, error) {
	invalid := errors.New("Invalid form · Revise and retry")
	if len(source) > 16<<10 || !utf8.ValidString(source) || !uniqueDesign(json.NewDecoder(strings.NewReader(source)), 0) {
		return mod.Manifest{}, invalid
	}
	var f formDesign
	dec := json.NewDecoder(strings.NewReader(source))
	dec.DisallowUnknownFields()
	if dec.Decode(&f) != nil || dec.Decode(new(json.RawMessage)) != io.EOF || strings.TrimSpace(f.Title) == "" || len(f.Fields) == 0 {
		return mod.Manifest{}, invalid
	}
	contract := mod.FormCapabilities()
	m := mod.Manifest{SchemaVersion: contract.SchemaVersion, ID: "preview", Name: "Preview", Menu: "Mods", Title: f.Title, Template: f.Template, Commands: []mod.Command{{ID: "show", Label: f.Button, Action: contract.RenderAction}}}
	for _, field := range f.Fields {
		m.Fields = append(m.Fields, mod.Field{ID: field.ID, Label: field.Label, Kind: field.Kind, Options: field.Options})
	}
	if err := mod.Validate(m); err != nil {
		return mod.Manifest{}, err
	}
	return m, nil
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
	if z := w.mods.wizard; z.fromBuilder && z.step == 5 {
		return "Enter Keep  ^E Edit  PgDn  Esc Back"
	}
	switch w.mods.wizard.design.stage {
	case designEditing:
		return "Enter Preview  Ctrl+U Clear  Esc Back"
	case designPreviewing:
		return "Enter Send   PgDn More   Esc Edit"
	case designWorking:
		return "Esc Cancel"
	}
	if w.mods.wizard.step == 5 && w.mods.wizard.kind == designTemplate {
		return "Enter Create   PgDn More   Esc Back"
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
			w.page(key)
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
	var rows []line
	for _, part := range wrap(source, r.w-4) {
		rows = append(rows, line{part, p.Text, false})
	}
	w.scroll = p.lines(rect{r.x, r.y + 3, r.w, r.h - 3}, rows, w.scroll, false)
}
