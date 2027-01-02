package mod_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowTemplateCapabilities(t *testing.T) {
	c := mod.WorkflowTemplateCapabilities()
	raw, err := json.Marshal(c)
	const want = `{"pack_version":1,"form_schema":1,"max_bytes":16384,"render_action":"render"}`
	if err != nil || string(raw) != want {
		t.Fatal("unexpected workflow contract", string(raw), err)
	}
	form := mod.FormCapabilities()
	if c.FormSchema != form.SchemaVersion || c.RenderAction != form.RenderAction {
		t.Fatal("workflow and form contracts disagree")
	}
}

func TestCheckWorkflowTemplate(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const name = "Private.json"
	data := portableWorkflow + strings.Repeat(" ", (16<<10)-len(portableWorkflow))
	if err := os.WriteFile(name, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	check, err := mod.CheckWorkflowTemplate(name)
	raw, marshalErr := json.Marshal(check)
	if err != nil || marshalErr != nil || string(raw) != `{"valid":true,"fields":2}` {
		t.Fatal("expected only validity and field count", err, marshalErr)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Fatal("unexpected file creation", err)
	}
	if raw, err := os.ReadFile(name); err != nil || string(raw) != data {
		t.Fatal("input changed")
	}
}

func TestCheckWorkflowTemplateFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	const name = "Private.json"
	for _, src := range []string{"", strings.Replace(portableWorkflow, `"form_schema":1`, `"form_schema":2`, 1), strings.Replace(portableWorkflow, "{risk}", "{private}", 1), strings.Replace(portableWorkflow, `"title"`, `"private":"secret","title"`, 1), portableWorkflow + strings.Repeat(" ", (16<<10)-len(portableWorkflow)+1)} {
		if src != "" {
			if err := os.WriteFile(name, []byte(src), 0600); err != nil {
				t.Fatal(err)
			}
		}
		_, loadErr := mod.LoadWorkflowTemplate(name)
		check, err := mod.CheckWorkflowTemplate(name)
		if err == nil || loadErr == nil || err.Error() != loadErr.Error() || check.Issue != err.Error() || check.Issue == "" {
			t.Fatal("expected safe import guidance", err)
		}
		raw, marshalErr := json.Marshal(check)
		if marshalErr != nil || string(raw) != `{"valid":false,"fields":0,"issue":"`+check.Issue+`"}` || strings.Contains(strings.ToLower(string(raw)), "private") || strings.Contains(string(raw), "secret") {
			t.Fatal("unexpected data in failure report")
		}
	}
}
