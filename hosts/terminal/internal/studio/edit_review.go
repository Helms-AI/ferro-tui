package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var reviewEdit = regexp.MustCompile(`(?is)^(?:please +)?(set|change|remove|clear) +(?:the +)?review +question\b(.*)$`)
var reviewValue = regexp.MustCompile(`(?i)^ +to +(.+)$`)

func editWorkflowReview(history *mod.Draft, text string) (bool, error) {
	match := reviewEdit.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return false, nil
	}
	current, ok := history.Current()
	if !ok || current.SchemaVersion != formSchema {
		return true, errors.New("Open a workflow preview first")
	}
	var question string
	switch strings.ToLower(match[1]) {
	case "clear", "remove":
		if match[2] != "" && match[2] != "." {
			return true, errors.New("Try “Remove the review question”")
		}
	default:
		value := reviewValue.FindStringSubmatch(match[2])
		if value == nil {
			return true, errors.New("Try “Set the review question to What could block release?”")
		}
		question = value[1]
	}
	if current.ReviewQuestion == question {
		return true, errors.New("Review question unchanged")
	}
	current.ReviewQuestion = question
	return true, history.Push(current)
}
