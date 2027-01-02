package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestInspectStarter(t *testing.T) {
	guide, err := mod.StarterGuide()
	if err != nil || len(guide.Starters) == 0 {
		t.Fatal("missing built-in catalog", err)
	}
	for _, item := range guide.Starters {
		t.Run(item.ID, func(t *testing.T) {
			want, err := mod.BundledDraft(mod.StarterRequest{SchemaVersion: item.SchemaVersion, Template: item.ID})
			if err != nil {
				t.Fatal(err)
			}
			got, err := mod.InspectStarter(item.ID)
			if err != nil || !reflect.DeepEqual(got, want) || got.Title != item.Title || got.ID != "preview" {
				t.Fatal("expected exact built-in preview", err)
			}
			got.Commands[0].Label = "changed"
			for i := range got.Fields {
				got.Fields[i].Label = "changed"
				if len(got.Fields[i].Options) > 0 {
					got.Fields[i].Options[0] = "changed"
				}
			}
			for i := range got.View {
				got.View[i].Kind = "changed"
				if len(got.View[i].Children) > 0 {
					got.View[i].Children[0].Label = "changed"
				}
			}
			again, err := mod.InspectStarter(item.ID)
			if err != nil || !reflect.DeepEqual(again, want) {
				t.Fatal("preview aliases the built-in template", err)
			}
		})
	}
}

func TestInspectStarterRejectsNonIDs(t *testing.T) {
	for _, input := range []string{
		"", "Greeting", "GREETING", "Git dashboard", "mission planning", "project", "unknown-private-id",
		" greeting", "greeting ", "../private/greeting", "/private/desk.json", "greeting\n", "greeting\x00", strings.Repeat("x", 49),
	} {
		got, err := mod.InspectStarter(input)
		if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) || input != "" && strings.Contains(err.Error(), input) || strings.Contains(err.Error(), "private") {
			t.Errorf("input %q should return a non-disclosing error and no preview", input)
		}
	}
}
