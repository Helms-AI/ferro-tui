package studio

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftRequestPrompt(t *testing.T) {
	for _, bad := range []string{"", "  ", "a\nb", "\x1b[2J", "hide\u202ereverse", "\xff", strings.Repeat("é", 2049)} {
		if got, err := draftPrompt(bad, nil); err == nil || got != "" {
			t.Fatal("accepted unclean or oversized instruction")
		}
	}
	instruction := strings.Repeat("é", 2048)
	if got, err := draftPrompt(instruction, nil); err != nil || got != designPrompt+instruction {
		t.Fatal("lost valid 4 KiB instruction", err)
	}
	current, err := decodeModDesign(validDesign)
	if err != nil {
		t.Fatal(err)
	}
	current.ID, current.Name, current.Menu = "private-id", "Private Name", "Private Menu"
	current.Before = "Private Neighbor"
	current.Fields[0].Default = "/private/default"
	current.Fields = append(current.Fields, mod.Field{ID: "level", Label: "Level", Kind: "select", Options: []string{"Low", "High"}})
	got, err := draftPrompt("  Add a due date  ", &current)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{designPrompt, "Add a due date", "full replacement", "field IDs", "Checklist", `"id":"owner"`, `"options":["Low","High"]`, `"button":"Show checklist"`, "{owner}"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(strings.ToLower(got), "private") || strings.Contains(got, `"default"`) || current.Fields[0].Default != "/private/default" {
		t.Fatal("metadata or defaults leaked, or draft changed")
	}
	current.Commands = nil
	if got, err := draftPrompt("Add a field", &current); got != "" || err == nil {
		t.Fatal("accepted a broken draft")
	}
}

func TestDraftRequestIsolatedGeneration(t *testing.T) {
	req := agent.Request{Dir: t.TempDir(), Prompt: designPrompt + "Create a checklist"}
	started := make(chan struct{})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	old := requestDraft(ctx, req, func(ctx context.Context, _ agent.Request, emit func(string)) error {
		close(started)
		<-ctx.Done()
		emit(validDesign)
		return nil
	})
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("draft did not start")
	}
	type observation struct {
		request agent.Request
		bounded bool
	}
	sent := make(chan observation, 1)
	next := requestDraft(t.Context(), req, func(ctx context.Context, r agent.Request, emit func(string)) error {
		deadline, ok := ctx.Deadline()
		sent <- observation{r, ok && time.Until(deadline) <= 2*time.Minute}
		emit(validDesign[:10])
		emit(validDesign[10:])
		return nil
	})
	cancel()
	if old == next {
		t.Fatal("reused reply channel")
	}
	select {
	case reply := <-old:
		if reply.err == nil || reply.proposal.Title != "" {
			t.Fatal("accepted a cancelled generation")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancellation did not propagate")
	}
	select {
	case reply := <-next:
		if reply.err != nil || reply.proposal.Title != "Checklist" {
			t.Fatal("failed to decode streamed proposal", reply.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("second draft timed out")
	}
	got := <-sent
	if !got.bounded || got.request.Prompt != req.Prompt || got.request.Dir == req.Dir || got.request.Dir == "" {
		t.Fatal("generation requires a deadline and a disposable directory")
	}
	if _, err := os.Stat(got.request.Dir); !os.IsNotExist(err) {
		t.Fatal("design workspace left behind")
	}
}
