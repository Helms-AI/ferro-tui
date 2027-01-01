package studio

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var (
	taskMapStart  = regexp.MustCompile(`(?i)^(?:please\s+)?map\s+task\s+status\b`)
	taskMapValues = regexp.MustCompile(`^ +"([^"]+)" +(?i:to) +"([^"]+)"\.?$`)
)

// Quoted values are exact cell data. Never infer a status from a title.
func (w *workspace) mapTaskStatus(text string) bool {
	text = strings.TrimSpace(text)
	prefix := taskMapStart.FindString(text)
	if prefix == "" {
		return false
	}
	pair := taskMapValues.FindStringSubmatch(text[len(prefix):])
	if pair == nil || clean(text) != text {
		w.notice = `Try “Map task status "Blocked" to "To do"”`
		return true
	}
	b := &w.mods.builder
	count, err := b.history.MapTaskStatus(mod.TaskStatusMapping{From: pair[1], To: pair[2]})
	if err != nil {
		w.notice = err.Error()
		return true
	}
	next, _ := b.history.Current()
	b.recordRevision(next)
	label := "1 task updated"
	if count != 1 {
		label = fmt.Sprintf("%d tasks updated", count)
	}
	b.turns[len(b.turns)-1].result = label
	return true
}
