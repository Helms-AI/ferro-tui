package studio

import "github.com/gdamore/tcell/v2"

func (w *workspace) workflowReaderKey(k *tcell.EventKey) bool {
	s := w.mods.workflow
	if s == nil || w.choice < 0 || w.choice >= len(s.sources) {
		return false
	}
	if s.reader == nil {
		if k.Key() != tcell.KeyRight {
			return false
		}
		s.reader = &workflowReader{source: s.sources[w.choice]}
		return true
	}
	switch k.Key() {
	case tcell.KeyEscape, tcell.KeyLeft:
		s.reader = nil
	case tcell.KeyRune:
		if k.Rune() == ' ' {
			w.toggleWorkflowStep(w.choice)
		}
	default:
		s.reader.move(k.Key())
	}
	return true
}
