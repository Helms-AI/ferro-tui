package mod_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftRename(t *testing.T) {
	form := draftForm("Status")
	form.Fields[0].Default = "Blocked"
	form.Submit = "Review"
	workflow, err := mod.PromptWorkflow("Keep this private prompt.")
	if err != nil {
		t.Fatal(err)
	}
	for _, initial := range []mod.Manifest{form, workflow, removalPreview(t, dashboardView())} {
		t.Run(initial.Title, func(t *testing.T) {
			var d mod.Draft
			if err := d.Push(initial); err != nil {
				t.Fatal(err)
			}
			want := initial
			want.Title = strings.Repeat("é", 40)
			if err := d.Rename(want.Title); err != nil {
				t.Fatal(err)
			}
			check := func(m mod.Manifest, revision uint64) {
				t.Helper()
				if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, m) || d.Revision() != revision {
					t.Fatalf("unexpected draft after revision %d", revision)
				}
			}
			check(want, 2)
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			check(initial, 3)
			for _, title := range []string{initial.Title, "", "  ", "private\n", "private\x1b", "private\u202e", "private\xff", want.Title + "x"} {
				if err := d.Rename(title); err == nil || strings.Contains(strings.ToLower(err.Error()), "private") {
					t.Fatalf("unsafe or missing refusal: %v", err)
				}
				check(initial, 3)
			}
			if !d.Redo() {
				t.Fatal("rejected title discarded redo")
			}
			check(want, 4)
		})
	}
}

func TestDraftRenameLimits(t *testing.T) {
	var d mod.Draft
	if err := d.Rename("Example"); err == nil || d.Revision() != 0 {
		t.Fatal("renamed empty preview")
	}
	m := draftForm("A")
	m.Template = strings.Repeat("<", 2600)
	source, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	m.Template += strings.Repeat("a", (16<<10)-len(source)-1)
	if err := d.Push(m); err != nil {
		t.Fatal(err)
	}
	if err := d.Rename("AB"); err == nil || d.Revision() != 1 {
		t.Fatal("accepted oversized manifest")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, m) {
		t.Fatal("oversized edit altered original")
	}
}
