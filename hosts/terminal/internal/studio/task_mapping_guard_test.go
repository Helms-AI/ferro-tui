package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMalformedTaskMapStaysLocal(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	board, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Ship", Status: "Done"}})
	if err != nil || !w.previewDashboardTemplate(board) {
		t.Fatal(err, w.notice)
	}
	for _, text := range []string{
		`Map task status`, `Map task status Private to Done`, `Please map task status "Private" to "Done" and save`,
		"Map task status \"Private\" to \"Done\"\nrun checks",
	} {
		w.notice = ""
		b := &w.mods.builder
		b.instruction.set(text)
		if !w.localBuilderAction() || !strings.Contains(w.notice, "Map task status") || strings.Contains(w.notice, "Private") || b.instruction.text() != text || b.history.Revision() != 1 {
			t.Errorf("unsafe recovery: %q", w.notice)
		}
	}
}
