package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestEditChoicesGuards(t *testing.T) {
	for _, cmd := range []string{
		"Change choices for Missing to Queued, Active, Ready",
		"Change choices for Owner to Queued, Active, Ready",
		"Change choices for Status to Queued, Active, QUEUED",
		"Change choices for Status to Queued, Active, Ready and save",
		"Change choices for Status to Queued, Active, Ready\nRun tests",
		"Change choices for Status to Queued, , Ready",
		"Change choices for Status to Ready",
		"Change choices for Status",
		"Change choices for Status to",
		"Change choices for",
	} {
		t.Run(cmd, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			m, err := mod.TextWorkflow("Daily", []string{"Owner", "Status"})
			if err != nil {
				t.Fatal(err)
			}
			m.Fields[1].Kind = "select"
			m.Fields[1].Options = []string{"Queued", "Ready"}
			m.Fields[1].Default = "Ready"
			if !w.previewFormTemplate(m) {
				t.Fatal(w.notice)
			}
			b := &w.mods.builder
			b.preview.textField().set("private answer")
			before, _ := b.history.Current()
			matched, err := w.localDraftEdit(cmd)
			if !matched || err == nil || strings.Contains(err.Error(), "private") {
				t.Errorf("expected safe local rejection, matched=%t err=%v", matched, err)
			}
			current, ok := b.history.Current()
			if !ok || b.history.Revision() != 1 || !reflect.DeepEqual(current, before) || !reflect.DeepEqual(b.preview.entry.Manifest, before) || b.preview.textField().text() != "private answer" {
				t.Fatal("rejected choice edit changed preview")
			}
			if w.menu != builderMenu || w.busy != "" || w.confirm != nil || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("escaped local correction")
			}
		})
	}
}
