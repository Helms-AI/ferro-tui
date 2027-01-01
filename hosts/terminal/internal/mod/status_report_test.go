package mod

import (
	"reflect"
	"strings"
	"testing"
)

func TestStatusReportTemplate(t *testing.T) {
	want := Manifest{
		SchemaVersion: 1, ID: "preview", Name: "Preview", Menu: "Mods", Title: "Status report",
		Template: "## {subject}\n\n**Status**   {status}\n\n{notes}",
		Fields: []Field{
			{ID: "subject", Label: "Subject", Kind: "text"},
			{ID: "status", Label: "Status", Kind: "select", Options: []string{"In progress", "Ready", "Blocked"}},
			{ID: "notes", Label: "Notes", Kind: "text"},
		},
		Commands: []Command{{ID: "report", Label: "Show report", Action: "render"}},
	}
	for range 8 {
		t.Run("independent", func(t *testing.T) {
			t.Parallel()
			m, err := StatusReportTemplate()
			if err != nil || !reflect.DeepEqual(m, want) {
				t.Fatalf("unexpected report %#v, error %v", m, err)
			}
			var draft Draft
			if err := draft.Push(m); err != nil {
				t.Fatal(err)
			}
			m.Fields[0].Label = "Changed"
			m.Fields[1].Options[0] = "Changed"
			m.Commands[0].Action = "exec"
		})
	}
}

func TestStatusReportPreview(t *testing.T) {
	const src = `{"schema_version":1,"id":"report","name":"Report","menu":"Tools","after":"Build","title":"Status report","template":"{subject}","fields":[{"id":"subject","label":"Subject","kind":"text","default":"private"}],"commands":[{"id":"report","label":"Show report","action":"render"}]}`
	m, err := bundledFormPreview("Status report", src)
	if err != nil || m.ID != "preview" || m.Name != "Preview" || m.Menu != "Mods" || m.After != "" || m.Fields[0].Default != "" {
		t.Fatal("expected a normalized draft", err)
	}
	for _, bad := range []string{
		strings.Replace(src, "render", "build", 1),
		strings.Replace(src, "render", "exec", 1),
		strings.Replace(src, `"schema_version":1`, `"schema_version":2`, 1),
		strings.Replace(src, `"id":"subject"`, `"private":1,"id":"subject"`, 1),
		strings.Replace(src, `"action":"render"`, `"action":"build","action":"render"`, 1),
		strings.Replace(src, "{subject}", "{missing}", 1),
		src + src,
	} {
		got, err := bundledFormPreview("Status report", bad)
		if err == nil || !reflect.DeepEqual(got, Manifest{}) || strings.Contains(err.Error(), "private") {
			t.Fatal("unsafe or missing refusal", err)
		}
	}
}
