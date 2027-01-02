package studio

import (
	"strings"
	"testing"
)

func TestDraftPreviewCuesStayInPreview(t *testing.T) {
	var v draftPreview
	draw := previewDisplay(t, &v, 10)
	m := previewExample()
	v.update(m)
	if got := draw(); !strings.Contains(got, "Hello ‹Name› / Low / false") {
		t.Fatal(got)
	}
	if v.form.values()["who"] != "" || v.form.inputsChanged() {
		t.Fatal("cue became an answer")
	}
	live, err := m.PreviewTemplate(v.form.values())
	if err != nil || live.Template != "Hello  / Low / false" {
		t.Fatal(live.Template, err)
	}
	v.textField().set("Renée")
	if got := draw(); strings.Contains(got, "‹Name›") || !strings.Contains(got, "Hello Renée") {
		t.Fatal(got)
	}
	v.textField().set("")
	if got := draw(); !strings.Contains(got, "Hello ‹Name›") {
		t.Fatal(got)
	}
}

// A cue repeated many times must not make a valid empty input invalid.
func TestDraftCueOverflowFallsBackToRenderedOutput(t *testing.T) {
	var v draftPreview
	draw := previewDisplay(t, &v, 10)
	m := previewExample()
	m.Fields[0].ID = "a"
	m.Fields[0].Label = strings.Repeat("A", 60)
	m.Template = "Start " + strings.Repeat("{a}", 2100) + "End"
	v.update(m)
	if got := draw(); !strings.Contains(got, "Start End") {
		t.Fatal(got)
	}
}
