package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSelectedFieldsGuards(t *testing.T) {
	for _, mode := range []string{"missing label", "repeated label", "ambiguous label", "stale source", "chained instruction", "conflicting field"} {
		t.Run(mode, func(t *testing.T) {
			source, err := mod.TextWorkflow("Daily", []string{"Notes", "Owner", "Deadline"})
			if err != nil {
				t.Fatal(err)
			}
			source.ID, source.Name = "brief", "Daily"
			source.Fields[0].Default = "private default"
			if mode == "ambiguous label" {
				source.Fields[2].Label = "OWNER"
			}
			w, e := withMod(t, source, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set("private draft")
			w.attachment = "private notes"
			destination := "Branch"
			if mode == "conflicting field" {
				destination = "Owner"
			}
			base, err := mod.TextWorkflow("Release", []string{destination})
			if err != nil || !w.previewFormTemplate(base) {
				t.Fatal("missing target preview", err, w.notice)
			}
			b := &w.mods.builder
			b.preview.textField().set("private answer")
			before, _ := b.history.Current()
			expected := e.Source
			command := "Add fields Notes and Owner from workflow Daily"
			switch mode {
			case "missing label":
				command = "Add fields Notes and Missing from workflow Daily"
			case "repeated label":
				command = "Add fields Notes and NOTES from workflow Daily"
			case "stale source":
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			case "chained instruction":
				command += " and save"
			}
			matched, err := w.localDraftEdit(command)
			if !matched || err == nil || strings.Contains(err.Error(), "private") {
				t.Errorf("expected local correction, matched=%t err=%v", matched, err)
			}
			current, ok := b.history.Current()
			if !ok || b.history.Revision() != 1 || !reflect.DeepEqual(current, before) || !reflect.DeepEqual(b.preview.entry.Manifest, before) || b.preview.textField().text() != "private answer" {
				t.Fatal("partial import changed the target or lost live input")
			}
			if string(mustRead(t, e.Path)) != expected || w.menu != builderMenu || w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("import changed source or escaped local editor", w.notice)
			}
		})
	}
}
