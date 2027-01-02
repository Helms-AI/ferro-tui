package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRenameField(t *testing.T) {
	const untouched = "Status: {status}\nNote **Status**   {status}\n**Status**   {status} trailing\n **Status**   {status}\n**Status**   {other}\n**Status** {status}"
	build := func(name string) mod.Manifest {
		m := draftForm("Status")
		m.Fields[0].Default = "Blocked"
		m.Fields[0].Label = name
		m.Fields = append(m.Fields, mod.Field{ID: "other", Label: "Other", Kind: "text", Default: "Status"})
		line := "**" + name + "**   {status}"
		m.Template = line + "\n" + untouched + "\n\n" + line
		return m
	}
	var d mod.Draft
	if err := d.Push(build("Status")); err != nil {
		t.Fatal(err)
	}
	if err := d.RenameField("sTaTuS", "Review state"); err != nil {
		t.Fatal(err)
	}
	check := func(name string, rev uint64) {
		t.Helper()
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, build(name)) || d.Revision() != rev {
			t.Fatal("unexpected renamed preview", got, d.Revision())
		}
	}
	check("Review state", 2)
	if !d.Undo() {
		t.Fatal("missing undo")
	}
	check("Status", 3)
	if !d.Redo() {
		t.Fatal("missing redo")
	}
	check("Review state", 4)
}

func TestRenameFieldProseOnly(t *testing.T) {
	m := draftForm("Review")
	var d mod.Draft
	if err := d.Push(m); err != nil {
		t.Fatal(err)
	}
	if err := d.RenameField("Status", "Release status"); err != nil {
		t.Fatal(err)
	}
	m.Fields[0].Label = "Release status"
	if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, m) {
		t.Fatal("unexpected prose edits", got)
	}
}

func TestRenameFieldGuards(t *testing.T) {
	var d mod.Draft
	if d.RenameField("Status", "State") == nil || d.Revision() != 0 {
		t.Fatal("accepted empty draft")
	}
	reject := func(m mod.Manifest, from, to string) {
		t.Helper()
		var d mod.Draft
		if d.Push(m) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
			t.Fatal("fixture")
		}
		if err := d.RenameField(from, to); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal("expected safe rejection", err)
		}
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, m) || d.Revision() != 3 || !d.Redo() {
			t.Fatal("failed rename changed history")
		}
	}
	reject(tabDraft(t, "Board", orderedTabs()), "Status", "Owner")
	m := draftForm("Review")
	m.Fields = append(m.Fields, mod.Field{ID: "who", Label: "Owner", Kind: "text"})
	for _, from := range []string{"", "private", "Stat", " Status", "Status "} {
		reject(m, from, "State")
	}
	for _, to := range []string{"", " ", "Status", "oWnEr", "2nd", "private\n", "private {status}", " end", strings.Repeat("a", 81)} {
		reject(m, "Status", to)
	}
	m.Fields[1].Label = "STATUS"
	reject(m, "Status", "State")
	long := draftForm("Long")
	long.Template = strings.Repeat("x", mod.FormCapabilities().MaxTemplateBytes-30) + "\n**Status**   {status}"
	reject(long, "Status", strings.Repeat("a", 40))
}
