package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestEditReviewGuards(t *testing.T) {
	const question = "Which blockers remain?"
	const set = "Set the review question to"
	const remove = "Remove the review question"
	for _, tc := range []struct {
		name, cmd          string
		present, dashboard bool
	}{
		{"missing question", set, true, false},
		{"placeholder", set + " Who is {owner}?", true, false},
		{"oversized", set + " " + strings.Repeat("é", 120) + "?", true, false},
		{"compound", remove + " and run tests", true, false},
		{"absent", remove, false, false},
		{"duplicate", set + " " + question, true, false},
		{"dashboard set", set + " " + question, false, true},
		{"dashboard remove", remove, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, dashboard := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			b := &w.mods.builder
			if tc.dashboard {
				if !w.previewDashboardTemplate(dashboard) {
					t.Fatal(w.notice)
				}
			} else {
				m, err := mod.TextWorkflow("Daily", []string{"Owner"})
				if err != nil {
					t.Fatal(err)
				}
				if tc.present {
					m.ReviewQuestion = question
				}
				if !w.previewFormTemplate(m) {
					t.Fatal(w.notice)
				}
				b.preview.textField().set("private answer")
			}
			before, _ := b.history.Current()
			next := before
			next.Title = "Later"
			if err := b.history.Push(next); err != nil || !b.history.Undo() {
				t.Fatal("prepare redo", err)
			}
			revision := b.history.Revision()
			matched, err := w.localDraftEdit(tc.cmd)
			if !matched || err == nil || strings.Contains(err.Error(), "private") {
				t.Errorf("expected local correction, matched=%t err=%v", matched, err)
			}
			if got, ok := b.history.Current(); !ok || b.history.Revision() != revision || !reflect.DeepEqual(got, before) || !reflect.DeepEqual(b.preview.entry.Manifest, before) || !tc.dashboard && b.preview.textField().text() != "private answer" {
				t.Fatal("rejected edit changed preview")
			}
			if !b.history.Redo() {
				t.Fatal("rejected edit dropped redo")
			}
			if got, _ := b.history.Current(); !reflect.DeepEqual(got, next) {
				t.Fatal("redo restored wrong preview")
			}
			if w.menu != builderMenu || w.busy != "" || w.confirm != nil || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.draft.text() != "private draft" {
				t.Fatal("escaped local correction")
			}
		})
	}
}

func TestEditReviewLocalCommands(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.TextWorkflow("Daily", []string{"Owner"})
	if err != nil || !w.previewFormTemplate(m) {
		t.Fatal(err, w.notice)
	}
	for i, step := range []struct{ cmd, want string }{
		{"Set the review question to Which blockers remain?", "Which blockers remain?"},
		{"Remove the review question", ""},
	} {
		if matched, err := w.localDraftEdit(step.cmd); !matched || err != nil {
			t.Fatal("expected local edit", step.cmd, err)
		}
		m.ReviewQuestion = step.want
		history := &w.mods.builder.history
		if got, ok := history.Current(); !ok || !reflect.DeepEqual(got, m) || history.Revision() != uint64(i+2) {
			t.Fatal("expected one question-only revision", step.cmd)
		}
	}
}
