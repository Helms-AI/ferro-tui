package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestLayoutEditCheckpoint(t *testing.T) {
	for _, scenario := range []string{"generated", "restored", "saved"} {
		t.Run(scenario, func(t *testing.T) {
			w := fixture(t)
			dashboard, err := decodeLayout(`{"split":"row","ratio":60,"a":{"pane":"chat"},"b":{"pane":"status"}}`)
			if err != nil {
				t.Fatal(err)
			}
			w.installDashboard(dashboard)
			w.draft.set("unfinished message")
			wantRatio := 60
			if scenario != "generated" {
				w.resize(5)
				wantRatio = 65
			}
			switch scenario {
			case "restored":
				checkpoint := w.saveLayout()
				w.open("Chat")
				w.restoreLayout(checkpoint)
			case "saved":
				w.saveAs("Engineering")
				saved, err := loadSettings(w.config)
				if err != nil || w.name != "Engineering" || saved.Layouts["Engineering"].Ratio != wantRatio {
					t.Fatal("layout was not saved", w.notice, err)
				}
			}
			keyboard(w, tcell.KeyF3)
			if scenario != "saved" {
				if w.confirm == nil || w.name != "" || w.layout.Ratio != wantRatio {
					t.Fatal("F3 discarded the unnamed layout before review", w.name, w.notice)
				}
				typeText(w, "n")
				if w.name != "" || w.layout.Ratio != wantRatio || w.draft.text() != "unfinished message" {
					t.Fatal("decline lost layout or Chat draft")
				}
				keyboard(w, tcell.KeyF3)
				typeText(w, "y")
			}
			if w.confirm != nil || w.name != "Project" || w.draft.text() != "unfinished message" {
				t.Fatal("F3 did not open Project cleanly", w.name, w.notice)
			}
		})
	}
}
