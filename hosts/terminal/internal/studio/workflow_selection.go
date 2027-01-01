package studio

import (
	"errors"
	"slices"
)

type workflowSelection struct {
	reader  *workflowReader
	display workflowDisplay
	sources []string
	marks   map[int]bool
}

func newWorkflowSelection(sources []string) workflowSelection {
	return workflowSelection{sources: slices.Clone(sources), marks: make(map[int]bool)}
}

func (s *workflowSelection) toggle(index int) {
	if index < 0 || index >= len(s.sources) {
		return
	}
	if s.marked(index) {
		delete(s.marks, index)
	} else {
		s.marks[index] = true
	}
}

func (s *workflowSelection) marked(index int) bool { return s.marks[index] }
func (s *workflowSelection) count() int            { return len(s.marks) }

func (s *workflowSelection) prompts(current []string, fallback int) ([]string, error) {
	if !slices.Equal(current, s.sources) {
		return nil, errors.New("Chat changed · reopen the picker")
	}
	if s.count() == 0 {
		if fallback < 0 || fallback >= len(s.sources) {
			return nil, errors.New("Choose a prompt first")
		}
		return []string{s.sources[fallback]}, nil
	}
	// The picker lists recent prompts first. Workflow steps follow the conversation.
	steps := make([]string, 0, s.count())
	for i, prompt := range slices.Backward(s.sources) {
		if s.marked(i) {
			steps = append(steps, prompt)
		}
	}
	return steps, nil
}
