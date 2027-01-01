package mod

import (
	"reflect"
	"testing"
)

func TestPullRequestReviewTemplate(t *testing.T) {
	want := Manifest{
		SchemaVersion: 1, ID: "preview", Name: "Preview", Menu: "Mods", Title: "Pull request review",
		ReviewQuestion: "What regressions and missing tests does this brief suggest? Distinguish evidence from assumptions and flag missing context.",
		Fields: []Field{
			{ID: "target", Kind: "text", Label: "PR or branch"},
			{ID: "focus", Kind: "select", Label: "Focus", Options: []string{"Correctness", "Regression risk", "Tests"}},
			{ID: "context", Kind: "text", Label: "Review notes"},
		},
		Commands: []Command{{ID: "brief", Label: "Show brief", Action: "render"}},
	}
	for range 4 {
		t.Run("independent", func(t *testing.T) {
			t.Parallel()
			m, err := PullRequestReviewTemplate()
			if err != nil {
				t.Fatal(err)
			}
			var d Draft
			if err := d.Push(m); err != nil {
				t.Fatal(err)
			}
			m.Template = ""
			if !reflect.DeepEqual(m, want) {
				t.Fatalf("unexpected review fields or commands: %+v", m)
			}
			m.Fields[0].Label = "Changed"
			m.Fields[1].Options[0] = "Changed"
			m.Commands[0].Action = "exec"
			again, err := PullRequestReviewTemplate()
			if err != nil {
				t.Fatal(err)
			}
			previous, _ := d.Current()
			if !reflect.DeepEqual(again, previous) {
				t.Fatal("caller edits leaked into subsequent previews")
			}
		})
	}
}

func TestPullRequestReviewBrief(t *testing.T) {
	m, err := PullRequestReviewTemplate()
	if err != nil {
		t.Fatal(err)
	}
	for _, focus := range []string{"", "Regression risk", "Tests"} {
		got, err := m.PreviewTemplate(map[string]string{"target": "feature/π", "focus": focus, "context": "Check retry handling for {target}."})
		if err != nil {
			t.Fatal(err)
		}
		if focus == "" {
			focus = "Correctness"
		}
		want := Invocation{Action: "render", Template: "Review feature/π with a focus on " + focus + ".\n\nPrioritize findings by severity. Cite the file and line for each issue and explain its impact. Flag missing context. Do not execute code or post comments.\n\nReview notes\nCheck retry handling for {target}."}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected review brief: %+v", got)
		}
	}
	if _, err := m.PreviewTemplate(map[string]string{"focus": "Publish"}); err == nil {
		t.Fatal("accepted unsupported review focus")
	}
}
