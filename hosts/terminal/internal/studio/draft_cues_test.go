package studio

import (
	"maps"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftCues(t *testing.T) {
	fields := []mod.Field{
		{ID: "owner", Kind: "text", Label: "Owner", Default: "old"},
		{ID: "name", Kind: "text", Label: "担当者 Équipe"},
		{ID: "notes", Kind: "text", Label: "Notes"},
		{ID: "space", Kind: "text", Label: "Space"},
		{ID: "risk", Kind: "select", Label: "Risk", Options: []string{"Low", "High"}},
		{ID: "reviewed", Kind: "toggle", Label: "Reviewed"},
	}
	values := map[string]string{"owner": "", "notes": "**keep** {owner}", "space": "  ", "risk": "", "reviewed": ""}
	original := maps.Clone(values)
	got := draftCues(fields, values)
	want := maps.Clone(values)
	want["owner"] = "‹Owner›"
	want["name"] = "‹担当者 Équipe›"
	if !maps.Equal(got, want) {
		t.Errorf("display inputs %q, want %q", got, want)
	}
	if !maps.Equal(values, original) {
		t.Fatal("modified original answers")
	}
	m := mod.Manifest{Fields: fields, Template: "{owner} {name} {notes} {space} {risk} {reviewed}"}
	out, err := m.PreviewTemplate(got)
	if err != nil || out.Template != "‹Owner› ‹担当者 Équipe› **keep** {owner}    Low false" {
		t.Errorf("incorrect preview %q, %v", out.Template, err)
	}
}

func TestDraftCuesMarkdown(t *testing.T) {
	const punctuation = "\x60|*_{}[]()<>~\\&"
	fields := []mod.Field{{ID: "name", Kind: "text", Label: "東京 " + punctuation + " café 🚀"}}
	cue := draftCues(fields, nil)["name"]
	if !strings.HasPrefix(cue, "‹東京 ") || !strings.HasSuffix(cue, " café 🚀›") || strings.ContainsAny(cue, punctuation) {
		t.Errorf("unsafe cue: %q", cue)
	}
}

func TestDraftCuesKeepOmittedDefaults(t *testing.T) {
	fields := []mod.Field{{ID: "name", Label: "Name", Kind: "text", Default: "Guest"}}
	answers := map[string]string{}
	display := draftCues(fields, answers)
	m := mod.Manifest{Fields: fields, Template: "Hello {name}"}
	if got, err := m.PreviewTemplate(display); err != nil || got.Template != "Hello Guest" {
		t.Fatalf("lost default: %q %v", got.Template, err)
	}
	display["name"] = "changed"
	if len(answers) != 0 {
		t.Fatal("display aliases original answers")
	}
}
