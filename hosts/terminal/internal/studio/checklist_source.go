package studio

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

var errReplyChecklist = errors.New("Choose one top-level checklist with a single line per task, like - [ ] Review API")

func checklistTasks(body string) ([]mod.TaskSnapshot, error) {
	if !canParseMarkdown(body) {
		return nil, errors.New("Reply too large · Choose a shorter checklist")
	}
	source := []byte(body)
	root := replyParser.Parse(text.NewReader(source))
	var list *ast.List
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		if candidate, ok := n.(*ast.List); ok {
			if list != nil {
				return nil, errReplyChecklist
			}
			list = candidate
		}
	}
	if list == nil || list.ChildCount() == 0 {
		return nil, errReplyChecklist
	}
	if list.ChildCount() > 32 {
		return nil, errors.New("Choose a checklist with up to 32 tasks")
	}
	tasks := make([]mod.TaskSnapshot, 0, list.ChildCount())
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		block := item.FirstChild()
		if item.ChildCount() != 1 || (block.Kind() != ast.KindTextBlock && block.Kind() != ast.KindParagraph) || block.Lines().Len() != 1 {
			return nil, errReplyChecklist
		}
		// Source lines retain literal markup and never expand link references.
		line := strings.TrimRight(string(block.Lines().Value(source)), "\r\n")
		if len(line) < 4 || line[3] != ' ' {
			return nil, errReplyChecklist
		}
		status := "To do"
		switch line[:3] {
		case "[ ]":
		case "[x]", "[X]":
			status = "Done"
		default:
			return nil, errReplyChecklist
		}
		title := strings.TrimSpace(line[4:])
		if title == "" || len(title) > 80 || !utf8.ValidString(title) || clean(line) != line {
			return nil, errors.New("Use a plain task title of 1–80 bytes")
		}
		tasks = append(tasks, mod.TaskSnapshot{Title: title, Status: status})
	}
	return tasks, nil
}
