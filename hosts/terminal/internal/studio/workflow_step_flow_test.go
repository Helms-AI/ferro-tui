package studio

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowStepFlow(t *testing.T) {
	const add = "Add saved workflow Desk as a step"
	for _, tc := range []struct{ name, ask string }{
		{"append", add},
		{"stale", add},
		{"unknown", "Add saved workflow Missing as a step"},
		{"missing name", "Add saved workflow as a step"},
		{"chained", add + " and save"},
		{"command", add + "; run tests"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source, err := mod.TextWorkflow("Team contacts", []string{"Owner", "Branch"})
			if err != nil {
				t.Fatal(err)
			}
			source.ID, source.Name = "team", "Desk"
			source.Fields[0].Default = "private default"
			source.Template = "Contact {owner} for branch {branch}"
			w, saved := withMod(t, source, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.mods.forms[saved.ID].fields["owner"].set("private answer")
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.Agent = "offline"
			w.agents = nil
			w.attachment = "private attachment"
			w.draft.set("Create a workflow called Release using template mission-planning")
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.preview.entry.Title != "Release" || len(b.preview.entry.Fields) != 4 {
				t.Fatal("expected named mission preview", w.notice)
			}
			original := b.preview.entry.Manifest
			if !b.focus {
				keyboard(w, tcell.KeyTab)
			}
			typeText(w, "Ship offline search")
			keyboard(w, tcell.KeyTab)
			if tc.name == "stale" {
				if err := os.WriteFile(saved.Path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			typeText(w, tc.ask)
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			check := func() {
				t.Helper()
				if w.menu != builderMenu || b.preview.form.values()["objective"] != "Ship offline search" || w.mods.forms[saved.ID].values()["owner"] != "private answer" || w.attachment != "private attachment" {
					t.Fatal("lost context or typed answer", w.notice)
				}
				if w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || len(w.mods.entries) != 1 || saved.Current() != (tc.name != "stale") {
					t.Fatal("unexpected dispatch or source change", w.notice)
				}
			}
			check()
			if tc.name != "append" {
				if b.history.Revision() != 1 || !reflect.DeepEqual(original, b.preview.entry.Manifest) || b.instruction.text() != tc.ask || w.notice == "" || strings.Contains(strings.ToLower(w.notice), "agent") {
					t.Fatal("expected local rejection preserving instruction and draft", w.notice)
				}
				return
			}
			combined := b.preview.entry.Manifest
			if b.history.Revision() != 2 || b.instruction.text() != "" || combined.Title != original.Title || len(combined.Fields) != 6 || !reflect.DeepEqual(combined.Fields[:4], original.Fields) || combined.Template != original.Template+"\n\n## "+source.Title+"\n\n"+source.Template {
				t.Fatal("expected a single appended step with original instructions", w.notice)
			}
			for i, f := range source.Fields {
				f.Default = ""
				if !reflect.DeepEqual(combined.Fields[4+i], f) || b.preview.form.values()[f.ID] != "" {
					t.Fatal("unexpected saved field or answer", f.ID)
				}
			}
			raw, err := json.Marshal(combined)
			if err != nil || strings.Contains(string(raw), "private") || strings.Contains(string(raw), "Ship offline search") {
				t.Fatal("copied private data into design", err)
			}
			keyboard(w, tcell.KeyCtrlZ)
			check()
			if !reflect.DeepEqual(original, b.preview.entry.Manifest) {
				t.Fatal("undo lost original draft")
			}
			keyboard(w, tcell.KeyCtrlY)
			check()
			if !reflect.DeepEqual(combined, b.preview.entry.Manifest) || b.preview.form.values()["owner"] != "" {
				t.Fatal("redo changed the appended step")
			}
		})
	}
}
