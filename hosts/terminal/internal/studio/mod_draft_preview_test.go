package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func previewExample() mod.Manifest {
	return mod.Manifest{
		SchemaVersion: 1, ID: "note", Name: "Note", Menu: "Tools",
		Fields: []mod.Field{
			{ID: "who", Label: "Name", Kind: "text"},
			{ID: "rank", Label: "Priority", Kind: "select", Options: []string{"Low", "High"}},
			{ID: "done", Label: "Done", Kind: "toggle"},
		},
		Commands: []mod.Command{{ID: "show", Label: "Show", Action: "render"}},
		Template: "Hello {who} / {rank} / {done}",
	}
}

func previewDisplay(t *testing.T, v *draftPreview, height int) func() string {
	t.Helper()
	s := composerScreen(t, 48, height)
	p := painter{s, defaults().palette(), 48, height}
	return func() string {
		s.Clear()
		v.draw(p, rect{0, 0, 48, height}, true)
		s.Show()
		return screenText(s)
	}
}

func TestDraftPreviewLiveInputAndRevision(t *testing.T) {
	var v draftPreview
	draw := previewDisplay(t, &v, 10)
	m := previewExample()
	v.update(m)
	for _, r := range "Ada" {
		v.key(tcell.NewEventKey(tcell.KeyRune, r, 0))
	}
	if got := draw(); !strings.Contains(got, "Hello Ada / Low / false") {
		t.Fatal(got)
	}
	v.click(1)
	v.key(tcell.NewEventKey(tcell.KeyDown, 0, 0))
	v.key(tcell.NewEventKey(tcell.KeyRight, 0, 0))
	if got := draw(); !strings.Contains(got, "Hello Ada / High / true") || v.textField() != nil {
		t.Fatal(got)
	}
	m.Fields[1].Options = []string{"Later", "Now"}
	m.Fields[0], m.Fields[2] = m.Fields[2], m.Fields[0]
	m.Template = "Edited {who} / {rank} / {done}"
	v.update(m)
	if got := draw(); !strings.Contains(got, "Edited Ada / Later / true") {
		t.Fatal(got)
	}
	v.click(2)
	if field := v.textField(); field == nil || field.text() != "Ada" {
		t.Fatal("text input lost after moving")
	}
	v.textField().set("Grace")
	if got := draw(); !strings.Contains(got, "Edited Grace") {
		t.Fatal(got)
	}
	m.Title = "Renamed"
	v.update(m)
	if got := draw(); !strings.Contains(got, "Edited Grace / Later / true") {
		t.Fatal("draft rename discarded values", got)
	}
	m.ID = "another-draft"
	v.update(m)
	if got := draw(); strings.Contains(got, "Grace") || !strings.Contains(got, "Later / false") {
		t.Fatal(got)
	}
}

func TestDraftPreviewIgnoresNonRenderAndInvalidForms(t *testing.T) {
	var v draftPreview
	draw := previewDisplay(t, &v, 8)
	for _, action := range []string{"", "build", "exec"} {
		m := previewExample()
		if action == "" {
			m.Commands = nil
		} else {
			c := mod.Command{ID: "other", Label: "Other", Action: action}
			if action == "exec" {
				c.Program, c.SHA256 = "bin/unavailable", strings.Repeat("a", 64)
			}
			m.Commands = append(m.Commands, c)
		}
		v.update(m)
		v.click(0)
		v.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
		if got := draw(); strings.Contains(got, "Hello") || v.textField() != nil {
			t.Fatal(got)
		}
	}
}

func TestDraftPreviewScrollAndRender(t *testing.T) {
	var v draftPreview
	draw := previewDisplay(t, &v, 8)
	m := previewExample()
	m.Template = "First\nsecond\nthird\nLast"
	v.update(m)
	if got := draw(); !strings.Contains(got, "First") || strings.Contains(got, "Last") {
		t.Fatal(got)
	}
	v.key(tcell.NewEventKey(tcell.KeyPgDn, 0, 0))
	if got := draw(); strings.Contains(got, "First") || !strings.Contains(got, "Last") {
		t.Fatal(got)
	}
	v.click(-1)
	v.click(10)
	v.click(3)
	if got := draw(); !strings.Contains(got, "First") {
		t.Fatal(got)
	}
}

func TestDraftPreviewInvalidTextAndKindChange(t *testing.T) {
	var v draftPreview
	m := previewExample()
	v.update(m)
	draw := previewDisplay(t, &v, 10)
	v.textField().set("Ada")
	draw()
	v.textField().set(strings.Repeat("x", 2049))
	if got := draw(); strings.Contains(got, "Hello Ada") || !strings.Contains(got, "2048 bytes") {
		t.Fatal("invalid input should hide stale output and explain the limit", got)
	}
	m.Fields[0].Kind = "toggle"
	v.update(m)
	if got := draw(); !strings.Contains(got, "Hello false / Low / false") || v.textField() != nil {
		t.Fatal("incompatible inputs leaked across revisions", got)
	}
}
