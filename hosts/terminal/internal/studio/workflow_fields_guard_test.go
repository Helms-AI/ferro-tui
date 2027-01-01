package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowFieldsGuards(t *testing.T) {
	for _, mode := range []string{"stale", "missing", "ambiguous", "duplicate ID", "duplicate label", "chained", "multiline"} {
		t.Run(mode, func(t *testing.T) {
			source, err := mod.TextWorkflow("Daily", []string{"Notes", "Owner"})
			if err != nil {
				t.Fatal(err)
			}
			source.ID, source.Name = "brief", "Daily"
			source.Fields[0].Default = "private default"
			if mode == "duplicate ID" {
				source.Fields[1].Label = "Reviewer"
			}
			if mode == "duplicate label" {
				source.Fields[1].Label = "bRaNcH"
			}
			w, e := withMod(t, source, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set("private draft")
			w.attachment = "private notes"
			fields := []string{"Branch"}
			if mode == "duplicate ID" {
				fields = []string{"Owner"}
			}
			base, err := mod.TextWorkflow("Release", fields)
			if err != nil || !w.previewFormTemplate(base) {
				t.Fatal("missing target preview", err, w.notice)
			}
			b := &w.mods.builder
			b.preview.textField().set("private answer")
			before, _ := b.history.Current()
			expected := e.Source
			cmd := "Add fields from workflow Daily"
			switch mode {
			case "stale":
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			case "missing":
				cmd = "Add fields from workflow Missing"
			case "ambiguous":
				other := source
				other.ID, other.Name = "second", "DAILY"
				if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil || len(entries) != 2 {
					t.Fatal("expected duplicate display names", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
			case "chained":
				cmd += " and save"
			case "multiline":
				cmd += "\nRun tests"
			}
			matched, err := w.localDraftEdit(cmd)
			if !matched || err == nil || strings.Contains(err.Error(), "private") {
				t.Errorf("expected safe local rejection, matched=%t err=%v", matched, err)
			}
			current, ok := b.history.Current()
			if !ok || b.history.Revision() != 1 || !reflect.DeepEqual(current, before) || !reflect.DeepEqual(b.preview.entry.Manifest, before) || b.preview.textField().text() != "private answer" {
				t.Fatal("failed import mutated the target draft")
			}
			if string(mustRead(t, e.Path)) != expected || w.menu != builderMenu || w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("failed import changed source or escaped local editor", w.notice)
			}
		})
	}
}
