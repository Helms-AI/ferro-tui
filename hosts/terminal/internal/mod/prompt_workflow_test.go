package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const workflowFields = "\n\nTarget: {target}\nNotes: {context}"

func TestPromptWorkflow(t *testing.T) {
	const prompt = "  Review π changes.\n\tKeep JSON like {\"status\":true} intact.  "
	want := mod.Manifest{
		SchemaVersion: 1, ID: "preview", Name: "Preview", Menu: "Mods", Title: "Reusable workflow",
		Template: prompt + workflowFields,
		Fields:   []mod.Field{{ID: "target", Label: "Target", Kind: "text"}, {ID: "context", Label: "Notes", Kind: "text"}},
		Commands: []mod.Command{{ID: "brief", Label: "Show brief", Action: "render"}},
	}
	m, err := mod.PromptWorkflow(prompt)
	if err != nil || !reflect.DeepEqual(m, want) {
		t.Fatalf("unexpected preview: %+v, %v", m, err)
	}
	var d mod.Draft
	if err := d.Push(m); err != nil {
		t.Fatal(err)
	}
	got, err := m.PreviewTemplate(map[string]string{"target": "feature/{context}", "context": "Verify λ"})
	if err != nil || !reflect.DeepEqual(got, mod.Invocation{Action: "render", Template: prompt + "\n\nTarget: feature/{context}\nNotes: Verify λ"}) {
		t.Fatalf("unexpected local brief: %+v, %v", got, err)
	}
	m.Commands[0].Action = "exec"
	m.Fields[0].Label = "Changed"
	again, err := mod.PromptWorkflow(prompt)
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatal("workflow reused a mutable preview")
	}
}

func TestPromptWorkflowGuards(t *testing.T) {
	maxBytes := mod.FormCapabilities().MaxTemplateBytes - len(workflowFields)
	atLimit := strings.Repeat("a", maxBytes-2) + "é"
	m, err := mod.PromptWorkflow(atLimit)
	if err != nil || m.Template != atLimit+workflowFields {
		t.Fatal("valid prompt rejected or truncated", err)
	}
	for name, text := range map[string]string{
		"empty": "", "whitespace": " \n\t ",
		"byte limit": atLimit + "x", "encoded source limit": strings.Repeat("<", maxBytes),
		"escape": "private\x1b[2J", "control": "private\x00", "bidi": "private\u202e", "encoding": "private\xff",
		"target": "private {target}", "context": "private {context}", "other": "{private-field_1}", "nested": "{{private}}",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := mod.PromptWorkflow(text)
			if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) || strings.Contains(strings.ToLower(err.Error()), "private") || strings.ContainsAny(err.Error(), "\x1b\n") || len(err.Error()) > 96 {
				t.Fatalf("expected safe refusal, got %v", err)
			}
		})
	}
}
