package studio

import (
	"errors"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

type modRequest struct {
	source            mod.Entry
	command, provider string
	fields            map[string]string
}

// Resolve the same immutable operation after any form input or approval.
// A reload, disable, removal or binary replacement invalidates this request.
func (r modRequest) verify(w *workspace) error {
	now := w.modNamed(r.source.ID)
	if now == nil || now.Path != r.source.Path || now.Digest != r.source.Digest || r.provider != w.provider().ID || !now.Supports(r.provider) {
		return errors.New("Mod changed · request the action again")
	}
	_, err := now.Invoke(r.provider, r.command, r.fields)
	return err
}

func (w *workspace) runMod(e mod.Entry, id string, v mod.Invocation, fields map[string]string) {
	req := modRequest{e, id, w.provider().ID, fields}
	c := v.Command
	if v.Action != "exec" {
		var ok bool
		c, ok = w.lookup(v.Action)
		if !ok || c.Risk == "private" || c.Risk == "mod" {
			w.notice = "Unknown Ferro action"
			return
		}
	}
	w.requestTool(c, func(cmd runner.Command) {
		if err := req.verify(w); err != nil {
			w.notice = err.Error()
			return
		}
		if w.busy != "" {
			w.notice = "Finish the active task first"
			return
		}
		if w.active().Mod == e.ID && !slices.ContainsFunc(w.layout.leaves(), func(n *node) bool { return n.Pane == "output" }) {
			n := w.active()
			before := *n
			n.divide("column", "output")
			if w.layout.validate(0) != nil {
				*n = before
				w.notice = "No room for Output · close a pane or use Ctrl+O to add Output"
				return
			}
		}
		w.mods.running = &req
		w.startTool(cmd)
	})
}

func (w *workspace) finishModTool(result runner.Result, browsing bool) {
	req := w.mods.running
	w.mods.running = nil
	if req == nil {
		return
	}
	id := req.source.ID
	f := w.mods.forms[id]
	e := w.modNamed(id)
	if e == nil || e.Disabled || e.Digest != req.source.Digest || e.Path != req.source.Path || f == nil {
		return
	}
	f.renderID = ""
	f.result = result.Text
	if !slices.ContainsFunc(req.source.Commands, func(c mod.Command) bool {
		return c.ID == req.command && (c.Action == "check" || c.Action == "test" || c.Action == "build")
	}) {
		return
	}
	if req.fields["failures"] == "true" && !result.Failed {
		f.result = "No failures"
		return
	}
	query := strings.ToLower(strings.TrimSpace(req.fields["filter"]))
	if query == "" {
		return
	}
	var lines []string
	if result.Diagnostics != nil {
		var matches []runner.Diagnostic
		for _, d := range result.Diagnostics {
			line := location(d) + " · " + d.Message
			if strings.Contains(strings.ToLower(line), query) {
				matches = append(matches, d)
				lines = append(lines, line)
			}
		}
		if !browsing {
			w.setDiagnostics(matches)
		}
	} else {
		for _, line := range strings.Split(result.Text, "\n") {
			if strings.Contains(strings.ToLower(line), query) {
				lines = append(lines, line)
			}
		}
	}
	f.result = strings.Join(lines, "\n")
	if len(lines) == 0 {
		f.result = "No matching results"
		if !browsing {
			w.output = f.result + " · F7 for full report"
		}
	}
}
