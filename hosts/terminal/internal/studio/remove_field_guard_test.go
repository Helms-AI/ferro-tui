package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRemoveFieldGuards(t *testing.T) {
	for _, mode := range []string{"last field", "custom prose", "missing label", "chained", "multiline", "no label"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			labels := []string{"Owner", "Notes"}
			if mode == "last field" {
				labels = labels[:1]
			}
			m, err := mod.TextWorkflow("Daily", labels)
			if err != nil {
				t.Fatal(err)
			}
			cmd := "Remove field Owner"
			switch mode {
			case "custom prose":
				m.Template = "Ask {owner} to review {notes}."
			case "missing label":
				cmd = "Remove field Missing"
			case "no label":
				cmd = "Remove field"
			case "chained":
				cmd += " and save"
			case "multiline":
				cmd += "\nRun tests"
			}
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
				t.Fatal("rejected removal changed preview")
			}
			if w.menu != builderMenu || w.busy != "" || w.confirm != nil || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("escaped local correction")
			}
		})
	}
}
