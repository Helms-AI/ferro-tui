package studio

import (
	"slices"
	"testing"
)

func TestWorkflowRequest(t *testing.T) {
	for _, text := range []string{
		"Turn this conversation into a reusable workflow", "Create a workflow from this chat", "Please turn this chat into a workflow.",
		"Create a reusable workflow from this conversation", "  Build a workflow from this conversation. ",
	} {
		if !workflowRequest(text) {
			t.Errorf("missed workflow request %q", text)
		}
	}
	for _, text := range []string{
		"Create a workflow", "Turn this conversation into a reusable workflow and run it", "Create a workflow from this chat for GitHub Actions",
		"Create a workflow from this chat.\nSend it", "How do I create a workflow from this chat?", "Build me a pull request review workflow",
	} {
		if workflowRequest(text) {
			t.Errorf("claimed %q", text)
		}
	}
}

func TestWorkflowSources(t *testing.T) {
	complete := &requestReport{state: requestComplete, requested: requestSettings{model: "private model"}}
	history := []turn{
		{who: "Codex", body: "orphan reply"},
		{who: "You", body: "Repeated"}, {who: "Codex", body: "first reply", report: complete},
		{who: "You", body: "Restored\n  prompt"}, {who: "Claude Code", body: "saved agent reply"},
		{who: "You", body: "Repeated"}, {who: "Codex", body: "private output", report: complete},
		{who: "You", body: "No answer"}, {who: "You", body: "Latest"}, {who: "Ollama", body: "done", report: complete},
		{who: "You", body: "Still pending"},
	}
	if got, want := workflowSources(history), []string{"Latest", "Repeated", "Restored\n  prompt"}; !slices.Equal(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestWorkflowSourcesRejectNonPrimaryOrIncompletePairs(t *testing.T) {
	for _, pair := range [][2]turn{
		{{who: "You", body: "interrupted", incomplete: true}, {who: "Codex", body: "done"}},
		{{who: "You", body: "partial"}, {who: "Codex", body: "cut off", incomplete: true}},
		{{who: "You", body: "side"}, {who: "Codex", body: "private", report: &requestReport{state: requestComplete, side: true}}},
		{{who: "You", body: "canceled"}, {who: "Codex", body: "private", report: &requestReport{state: requestCanceled}}},
		{{who: "You", body: "failed"}, {who: "Codex", body: "private", report: &requestReport{state: requestFailed}}},
		{{who: "You", body: "pending"}, {who: "Codex", body: "private", report: &requestReport{state: requestRunning}}},
		{{who: "You", body: "no reply"}, {who: "Codex", body: "   "}},
		{{who: "You", body: "  "}, {who: "Codex", body: "private"}},
		{{who: "You", body: "no role"}, {body: "private"}},
		{{who: "Claude Code", body: "private"}, {who: "Codex", body: "private"}},
	} {
		if got := workflowSources(pair[:]); len(got) != 0 {
			t.Errorf("unexpected prompt %q", got)
		}
	}
}
