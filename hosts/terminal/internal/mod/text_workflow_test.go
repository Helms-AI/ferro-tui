package mod_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTextWorkflow(t *testing.T) {
	labels := []string{"Owner", "Next-step", "Risk 2"}
	form, err := mod.TextWorkflow("Release 日本語", labels)
	if err != nil {
		t.Fatal(err)
	}
	labels[0] = "Changed"
	want := []mod.Field{{ID: "owner", Label: "Owner", Kind: "text"}, {ID: "next_step", Label: "Next-step", Kind: "text"}, {ID: "risk_2", Label: "Risk 2", Kind: "text"}}
	var d mod.Draft
	if err := d.Push(form); err != nil || form.SchemaVersion != 1 || form.Title != "Release 日本語" || len(form.Commands) != 1 || form.Commands[0].Action != "render" || !reflect.DeepEqual(form.Fields, want) {
		t.Fatal("unexpected form", form, err)
	}
	rendered, err := form.PreviewTemplate(map[string]string{"owner": "Alex", "next_step": "Review", "risk_2": "Delays"})
	if err != nil || rendered.Template != "## Release 日本語\n\n**Owner**   Alex\n\n**Next-step**   Review\n\n**Risk 2**   Delays" {
		t.Fatal("unexpected rendered workflow", rendered.Template, err)
	}
	if err := d.AddTextField("Owner"); err == nil {
		t.Fatal("allowed duplicate edit")
	}
	if err := d.AddTextField("Due date"); err != nil {
		t.Fatal(err)
	}
	extended, _ := d.Current()
	built, err := mod.TextWorkflow(form.Title, []string{"Owner", "Next-step", "Risk 2", "Due date"})
	if err != nil || !reflect.DeepEqual(extended, built) {
		t.Fatal("workflow fields disagree with editor", err)
	}
}

func TestTextWorkflowLimits(t *testing.T) {
	labels := make([]string, mod.FormCapabilities().MaxFields+1)
	for i := range labels {
		labels[i] = fmt.Sprintf("Field %d", i)
	}
	for _, count := range []int{1, len(labels) - 1} {
		if m, err := mod.TextWorkflow(strings.Repeat("é", 40), labels[:count]); err != nil || len(m.Fields) != count {
			t.Fatal("valid boundary rejected", count, err)
		}
	}
	reject := func(title string, fields []string) {
		t.Helper()
		m, err := mod.TextWorkflow(title, fields)
		if err == nil || strings.Contains(err.Error(), "private") || !reflect.DeepEqual(m, mod.Manifest{}) {
			t.Fatal("expected safe rejection without partial form", m, err)
		}
	}
	for _, title := range []string{"", " ", "private\x1b", "private\n", "private\u202e", "private\xff", "private {owner}", "private {unknown}", strings.Repeat("é", 41)} {
		reject(title, []string{"Owner"})
	}
	for _, fields := range [][]string{nil, {}, labels, {""}, {"private!"}, {"private\n"}, {"3 fields"}, {"Owner", "owner"}, {"Next step", "next-step"}, {"Next_step", "Next  step"}, {strings.Repeat("a", 49)}} {
		reject("Release", fields)
	}
}
