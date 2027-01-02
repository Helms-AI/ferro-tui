package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestChecklistTasks(t *testing.T) {
	for _, tc := range []struct {
		body string
		want []mod.TaskSnapshot
	}{
		{"Private intro\n\n- [ ] Review API\n- [x] Run tests\n- [X] Ship\n\nPrivate outro", []mod.TaskSnapshot{{Title: "Review API", Status: "To do"}, {Title: "Run tests", Status: "Done"}, {Title: "Ship", Status: "Done"}}},
		{"~~~text\n- [ ] Private example\n~~~\n\n* [X] `test` **CI** &amp; {{text}}\r\n* [ ] 東京  QA\r\n", []mod.TaskSnapshot{{Title: "`test` **CI** &amp; {{text}}", Status: "Done"}, {Title: "東京  QA", Status: "To do"}}},
		{"1. [ ] First\n\n2. [x] Second", []mod.TaskSnapshot{{Title: "First", Status: "To do"}, {Title: "Second", Status: "Done"}}},
		{"- [ ] " + strings.Repeat("a", 80), []mod.TaskSnapshot{{Title: strings.Repeat("a", 80), Status: "To do"}}},
	} {
		got, err := checklistTasks(tc.body)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("got %+v %v want %+v", got, err, tc.want)
		}
	}
}
func TestChecklistTasksRejectPartial(t *testing.T) {
	for _, body := range []string{
		"- [x] reference\n\n[x]: https://example.org", "", "Private [x] prose", "~~~\n- [x] Private\n~~~", "> - [ ] Private", "    - [ ] Private",
		"- [ ] First\n- Private", "- Private\n- [x] Second", "- [ ] First\n  - [x] Private",
		"- [ ] First\n  Private continuation", "- [x] First\n\n  Private continuation",
		"- [x] First\n\nPrivate prose\n\n- [ ] Second", "- [ ] First\n* [ ] Private",
		"- [ ]", "- [X]   ", "- [x]Private", "- [-] Private", "- [x] Private\u202e", "- [x] Private\x1b",
		strings.Repeat("- [ ] First\n", 33),
		"- [ ] " + strings.Repeat("a", 81), strings.Repeat("Private ", 17000) + "\n\n- [ ] First",
	} {
		got, err := checklistTasks(body)
		if err == nil || got != nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe partial result for %.70q", body)
		}
	}
}
