package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestStarterFormDraft(t *testing.T) {
	for _, tc := range []struct {
		title  string
		kind   int
		values map[string]string
		output string
	}{
		{"Greeting", 0, map[string]string{"name": "Casey"}, "Hello, Casey!"},
		{"Status report", 2, map[string]string{"subject": "Check", "status": "Blocked", "notes": "Fix input"}, "Blocked"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			m, err := starterFormDraft(tc.title)
			if err != nil {
				t.Fatal(err)
			}
			want := modWizard{name: tc.title, kind: tc.kind, menu: "Mods"}.manifest()
			want.ID, want.Name = "preview", "Preview"
			if !reflect.DeepEqual(m, want) || m.Title != tc.title || m.SchemaVersion != 1 {
				t.Fatal("expected wizard form with preview identity", m)
			}
			var history mod.Draft
			if err := history.Push(m); err != nil {
				t.Fatal(err)
			}
			out, err := m.PreviewTemplate(tc.values)
			if err != nil || out.Action != "render" || !strings.Contains(out.Template, tc.output) {
				t.Fatal("local preview failed", out, err)
			}
			m.Fields[0].Label = "changed"
			m.Commands[0].Action = "exec"
			if tc.kind == 2 {
				m.Fields[1].Options[0] = "changed"
			}
			again, err := starterFormDraft(tc.title)
			if err != nil || !reflect.DeepEqual(again, want) {
				t.Fatal("starter shared mutable state", err)
			}
		})
	}
}

func TestStarterFormDraftRejectsUnknown(t *testing.T) {
	for _, title := range []string{"", "Project checks", "Formatted report", "Greeting and run tests", "private\x1b[2J"} {
		m, err := starterFormDraft(title)
		if err == nil || !reflect.DeepEqual(m, mod.Manifest{}) || strings.Contains(err.Error(), "private") {
			t.Fatalf("expected safe rejection for %q: %v", title, err)
		}
	}
}
