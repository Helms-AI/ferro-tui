package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowQuestionSource(t *testing.T) {
	m, err := mod.PromptWorkflow("Review")
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Template = "brief", "Weekly Review", "Review {target}"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.agents = nil
	w.prefs.Agent = "offline"
	f := w.mods.forms[e.ID]
	f.fields["target"].set("feature")
	f.fields["context"].set("private notes")
	if _, err := w.workflowQuestionSource(e.ID); err == nil || f.provenance != nil || f.result != "" {
		t.Fatal("unrendered form accepted or changed")
	}
	v, err := e.PreviewTemplate(f.values())
	if err != nil {
		t.Fatal(err)
	}
	f.setTemplate(e.Commands[0].ID, v.Template, f.values())
	want := workflowQuestionSnapshot{id: e.ID, path: e.Path, label: e.Name, digest: e.Digest, body: "Review feature"}
	for _, name := range []string{"weekly REVIEW", e.ID} {
		got, err := w.workflowQuestionSource(name)
		if err != nil || got != want {
			t.Fatal("expected only rendered brief with identity", err)
		}
	}
}

func TestWorkflowQuestionSourceRejectsStale(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*modForm)
	}{
		{"different registration", func(f *modForm) { f.path += ".old" }},
		{"wrong action", func(f *modForm) { f.renderID = "other" }},
		{"different output", func(f *modForm) { f.result += "private" }},
		{"missing provenance", func(f *modForm) { f.provenance = nil }},
		{"missing input", func(f *modForm) { delete(f.fields, "context") }},
		{"input edited", func(f *modForm) { f.fields["context"].set("private update") }},
		{"tool output", func(f *modForm) { f.provenance.tool = "test" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			f := w.mods.forms[e.ID]
			v, err := e.PreviewTemplate(f.values())
			if err != nil {
				t.Fatal(err)
			}
			f.setTemplate(e.Commands[0].ID, v.Template, f.values())
			tc.change(f)
			before, prior := f.result, f.provenance
			got, err := w.workflowQuestionSource(e.ID)
			if err == nil || strings.Contains(err.Error(), "private") || got != (workflowQuestionSnapshot{}) || f.result != before || f.provenance != prior {
				t.Fatal("accepted stale result or refreshed form")
			}
		})
	}
}

func TestWorkflowQuestionSourceRechecksRegistration(t *testing.T) {
	w, e := workflowLookupFixture(t)
	f := w.mods.forms[e.ID]
	v, err := e.PreviewTemplate(f.values())
	if err != nil {
		t.Fatal(err)
	}
	f.setTemplate(e.Commands[0].ID, v.Template, f.values())
	if _, err := w.workflowQuestionSource(e.ID); err != nil {
		t.Fatal(err)
	}
	w.agents = []agent.Provider{{ID: "claude", Name: "Claude Code"}}
	w.prefs.Agent = "claude"
	if _, err := w.workflowQuestionSource(e.ID); err == nil {
		t.Fatal("unsupported provider accepted")
	}
	w.agents = nil
	w.prefs.Agent = "offline"
	if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := w.workflowQuestionSource(e.ID); err == nil {
		t.Fatal("changed source accepted")
	}
}
