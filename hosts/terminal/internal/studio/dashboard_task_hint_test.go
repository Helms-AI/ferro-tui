package studio

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBoardPreviewTaskSuggestion(t *testing.T) {
	for _, count := range []int{1, 2, 32} {
		tasks := []mod.TaskSnapshot{{Title: "review API", Status: "Done"}}
		for i := 1; i < count; i++ {
			title := fmt.Sprintf("Task %d", i)
			if i == 1 {
				title = "Write tests"
			}
			tasks = append(tasks, mod.TaskSnapshot{Title: title, Status: "To do"})
		}
		m, err := mod.ProjectBoardWithTasks("Weekly", tasks)
		if err != nil {
			t.Fatal(err)
		}
		w, _ := templatePreviewFixture(t)
		if !w.previewDashboardTemplate(m) {
			t.Fatal(w.notice)
		}
		keyboard(w, tcell.KeyTab)
		s := composerScreen(t, 40, 14)
		w.paint(s)
		text := screenText(s)
		if count == 32 {
			if strings.Contains(text, "Add task ") {
				t.Errorf("offered task on full board: %s", text)
			}
			continue
		}
		want := "Add task Write tests"
		if count == 2 {
			want = "Add task Review API 2"
		}
		if !strings.Contains(text, want) || strings.Contains(text, "Add the file count") {
			t.Errorf("missing %q in %s", want, text)
			continue
		}
		typeText(w, want)
		keyboard(w, tcell.KeyEnter)
		b := &w.mods.builder
		if b.history.Revision() != 2 || b.request.Prompt != "" {
			t.Errorf("suggestion did not apply locally: %s", w.notice)
		}
	}
}
