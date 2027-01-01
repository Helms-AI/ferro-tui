package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestChangeChoices(t *testing.T) {
	m, err := mod.StatusReportTemplate()
	if err != nil {
		t.Fatal(err)
	}
	var d mod.Draft
	if err := d.Push(m); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]string{nil, {"Only"}, {"One", "one"}, {" X", "Y"}, m.Fields[1].Options} {
		if d.ChangeChoices("Status", bad) == nil || d.Revision() != 1 {
			t.Fatal("invalid edit pushed")
		}
	}
	options := []string{"Waiting", "Assigned"}
	if err := d.ChangeChoices("status", options); err != nil {
		t.Fatal(err)
	}
	options[0] = "mutated"
	got, _ := d.Current()
	if got.Fields[1].Initial() != "Waiting" || got.Template != m.Template || !d.Undo() {
		t.Fatal("not isolated")
	}
	old, _ := d.Current()
	if !reflect.DeepEqual(old, m) {
		t.Fatal("undo lost choices")
	}
}
