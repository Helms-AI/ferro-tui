package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

type replyCapabilities struct{ table, checklist bool }

// Cheap literal checks skip parsing ordinary prose. The bounded extractors
// and preview builders decide eligibility, just as they do on activation.
func availableReplyDesigns(body string) replyCapabilities {
	var result replyCapabilities
	if len(body) > 128<<10 {
		return result
	}
	if strings.Contains(body, "|") && strings.Contains(body, "---") {
		if sources, err := replyTableSources(body); err == nil {
			for _, source := range sources {
				if _, matched, err := parseTableBody("Chat table", source); matched && err == nil {
					result.table = true
					break
				}
			}
		}
	}
	if strings.Contains(body, "[ ] ") || strings.Contains(body, "[x] ") || strings.Contains(body, "[X] ") {
		if tasks, err := checklistTasks(body); err == nil {
			_, err = mod.ProjectBoardWithTasks("Project board", tasks)
			result.checklist = err == nil
		}
	}
	return result
}
