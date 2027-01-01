package mod_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftAddPackSection(t *testing.T) {
	path := packFile(t, packHeader+"["+portableDashboard+","+linkDashboard+"]}")
	loaded, err := mod.LoadDashboardTemplates(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	loaded = append(loaded, savedSectionSource(t))
	sections, err := mod.NewDashboardSections(loaded)
	if err != nil {
		t.Fatal(err)
	}
	loaded[2].Title = "Changed"
	loaded[2].Commands[0].Action = "exec"
	table := &loaded[2].View[0].Children[1].Children[1]
	table.Columns[0] = "changed"
	table.Rows[0][0] = "changed"
	initial := removalPreview(t, []mod.Component{{Kind: "text", Value: "Initial"}})
	var d mod.Draft
	if err := d.Push(initial); err != nil {
		t.Fatal(err)
	}
	if err := d.AddPackSection(sections, "  heALTH "); err != nil {
		t.Fatal(err)
	}
	want := removalPreview(t, []mod.Component{initial.View[0], {Kind: "group", Label: "Health", Children: dashboardView()}})
	if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) || d.Revision() != 2 {
		t.Fatal("section retained caller mutations or lost commands")
	}
	if err := d.AddPackSection(sections, "Health"); err == nil {
		t.Fatal("duplicate title")
	}
	if err := d.AddPackSection(sections, "Links"); err != nil {
		t.Fatal(err)
	}
	if !d.Undo() {
		t.Fatal("missing section undo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
		t.Fatal("undo changed unrelated section")
	}
	if err := d.AddPackSection(sections, "private path"); err == nil || strings.Contains(err.Error(), "private") || !d.Redo() {
		t.Fatal("unknown title leaked input or changed redo")
	}
	if err := d.AddDashboardSection("Mod health"); err == nil {
		t.Fatal("duplicate navigation allowed")
	}
}

func TestDashboardSectionsRejectInvalidInput(t *testing.T) {
	good := savedSectionSource(t)
	bad := savedSectionSource(t)
	bad.Title = "Other"
	bad.Commands[0].Action = "exec"
	dup := savedSectionSource(t)
	dup.Title = " health "
	var d mod.Draft
	if err := d.Push(removalPreview(t, []mod.Component{{Kind: "text", Value: "Ready"}})); err != nil {
		t.Fatal(err)
	}
	for _, items := range [][]mod.Manifest{nil, {good, bad}, {good, dup}, {good, draftForm("Form")}} {
		sections, err := mod.NewDashboardSections(items)
		if err == nil || strings.Contains(err.Error(), "private") {
			t.Fatalf("unsafe or missing rejection: %v", err)
		}
		if d.AddPackSection(sections, "Health") == nil || d.Revision() != 1 {
			t.Fatal("partial pack escaped")
		}
	}
}

func TestDraftPackSectionGuards(t *testing.T) {
	sections, err := mod.NewDashboardSections([]mod.Manifest{savedSectionSource(t)})
	if err != nil {
		t.Fatal(err)
	}
	var d mod.Draft
	if d.AddPackSection(sections, "Health") == nil {
		t.Fatal("empty draft accepted")
	}
	full := make([]mod.Component, mod.DashboardCapabilities().MaxComponents)
	for i := range full {
		full[i] = mod.Component{Kind: "text", Value: "Ready"}
	}
	self := removalPreview(t, dashboardView())
	self.Title = "Health"
	for _, m := range []mod.Manifest{draftForm("Example"), self, removalPreview(t, full)} {
		if err := d.Push(m); err != nil {
			t.Fatal(err)
		}
		rev := d.Revision()
		if d.AddPackSection(sections, "Health") == nil || d.Revision() != rev {
			t.Fatal("accepted invalid composition")
		}
	}
}
