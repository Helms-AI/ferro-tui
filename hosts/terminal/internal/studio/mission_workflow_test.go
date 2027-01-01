package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"strings"
	"testing"
)

func TestMissionWorkflowDraftContract(t *testing.T) {
	m, err := starterFormDraft("Mission planning")
	if err != nil {
		t.Fatal(err)
	}
	var draft mod.Draft
	if draft.Push(m) != nil || len(m.Fields) != 4 || len(m.Commands) != 1 || m.Commands[0].Action != "render" || m.OpenKey != "" {
		t.Fatal("invalid mission starter")
	}
	for i, id := range []string{"objective", "scope", "verification", "stop"} {
		if m.Fields[i].ID != id || m.Fields[i].Default != "" || !strings.Contains(m.Template, "{"+id+"}") {
			t.Fatal("missing blank field", id)
		}
	}
	m.Fields[0].Label = "changed"
	m.Commands[0].Action = "check"
	next, err := starterFormDraft("Mission planning")
	if err != nil || next.Fields[0].Label != "Objective" || next.Commands[0].Action != "render" {
		t.Fatal("mutable starter shared between drafts")
	}
}
