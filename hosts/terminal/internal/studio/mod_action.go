package studio

import (
	"errors"
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

type modRequest struct {
	receipt           *modReceipt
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

// Each reconciled form identifies one observed dashboard revision. Retaining
// its identity also rejects an invalid edit followed by byte-identical repair.
type dashboardApproval struct {
	form  *modForm
	path  string
	stamp sourceStamp
}

func (w *workspace) dashboardApproval(id, program string) (dashboardApproval, bool) {
	path := runner.Resolve(w.bin, program)
	stamp, err := modToolStamp(path)
	form := w.mods.forms[id]
	return dashboardApproval{form: form, path: path, stamp: stamp}, err == nil && form != nil
}

func (w *workspace) runMod(e mod.Entry, id string, v mod.Invocation, fields map[string]string) {
	req := modRequest{source: e, command: id, provider: w.provider().ID, fields: fields}
	c, ok := w.modTool(v)
	if !ok {
		return
	}
	var approval dashboardApproval
	if e.SchemaVersion == 2 {
		approval, ok = w.dashboardApproval(e.ID, c.Program)
		if !ok {
			w.notice = "Dashboard action unavailable"
			return
		}
	}
	w.requestTool(c, func(cmd runner.Command) {
		if e.SchemaVersion == 2 {
			if current, valid := w.dashboardApproval(e.ID, cmd.Program); !valid || current != approval {
				w.notice = "Mod changed · request the action again"
				return
			}
		}
		if err := req.verify(w); err != nil {
			w.notice = err.Error()
			return
		}
		w.startModTool(req, cmd)
	})
}

func (w *workspace) modTool(v mod.Invocation) (runner.Command, bool) {
	c := v.Command
	if v.Action != "exec" {
		var ok bool
		c, ok = w.lookup(v.Action)
		if !ok || c.Risk == "private" || c.Risk == "mod" {
			w.notice = "Unknown Ferro action"
			return runner.Command{}, false
		}
	}
	return c, true
}

func (w *workspace) startModTool(req modRequest, cmd runner.Command) {
	if w.busy != "" {
		w.notice = "Finish the active task first"
		return
	}
	if w.active().Mod == req.source.ID && !slices.ContainsFunc(w.layout.leaves(), func(n *node) bool { return n.Pane == "output" }) {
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
}

func (w *workspace) finishModTool(result runner.Result, browsing bool) {
	req := w.mods.running
	w.mods.running = nil
	if req == nil {
		return
	}
	if req.receipt != nil {
		req.receipt.outcome = result.Outcome()
	}
	id := req.source.ID
	f, e := w.mods.forms[id], w.modNamed(id)
	if e == nil || e.Disabled || e.Problem != "" || e.Digest != req.source.Digest || e.Path != req.source.Path || f == nil {
		return
	}
	var run runEntry
	if len(w.runs.latest) > 0 {
		run = w.runs.latest[0]
	}
	run.result = result
	matches, filtered := f.setToolResult(req.command, req.fields, run)
	if req.receipt != nil {
		req.receipt.preview = f.provenance.filterSummary
	}
	// Only the initiating form may filter the live Output pane. F7 and any
	// selected historical report always retain the original diagnostics.
	if browsing || !filtered {
		return
	}
	if result.Diagnostics != nil {
		w.setDiagnostics(matches)
	}
	if f.provenance.noMatches {
		w.output = f.result + " · F7 for full report"
	}
}
