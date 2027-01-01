package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestHandoffWorkflowIntent(t *testing.T) {
	const prefix = "Please make a handoff from pending tasks on dashboard "
	for _, tc := range []struct{ request, board, workflow string }{
		{"Desk", "Desk", ""},
		{"Desk USING workflow Release gate.", "Desk", "Release gate"},
		{`"Desk using workflow A" using workflow "QA: on hold"`, "Desk using workflow A", "QA: on hold"},
		{"Desk using workflow", "", ""},
		{"Desk using workflow QA using workflow Ops", "", ""},
		{"Desk using workflow QA and send", "", ""},
		{"Desk using workflow QA\nthen Delete", "", ""},
	} {
		text := prefix + tc.request
		req, matched, err := parseTaskHandoff(text)
		board, scope := req.board, req.scope
		if !matched || (err != nil) != (tc.board == "") || req.workflow != tc.workflow || board != tc.board || (err == nil && scope != mod.TasksPending) {
			t.Errorf("%q gave %q, %q, %v, %v", text, board, scope, matched, err)
		}
	}
}
