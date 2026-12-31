package agent

import "strings"

// Claude emits deltas without separators between assistant blocks. Delay
// spacing until the next visible text so tool-only blocks add no blank rows.
type claudeParagraphs struct {
	pending  bool
	newlines int
	fenced   bool
	ticks    int
}

func claudeBoundary(e event) bool {
	switch e.Type {
	case "assistant", "user", "tool_progress":
		return true
	case "stream_event":
		switch e.Event.Type {
		case "message_start", "message_stop", "content_block_start", "content_block_stop":
			return true
		}
	}
	return false
}

func (p *claudeParagraphs) join(text string) string {
	continuesFence := p.ticks > 0 && p.ticks < 3 && strings.HasPrefix(text, "`")
	if p.pending && !p.fenced && !continuesFence {
		leading := len(text) - len(strings.TrimLeft(text, "\n"))
		if leading < len(text) {
			if missing := 2 - p.newlines - leading; missing > 0 {
				text = strings.Repeat("\n", missing) + text
			}
			p.pending = false
		}
	} else {
		p.pending = false
	}

	// Preserve structured Ferro proposals and diffs byte for byte, even
	// when a fence or a line in the proposal spans multiple stream blocks.
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			p.newlines++
			p.ticks = 0
			continue
		}
		p.newlines = 0
		if text[i] == '`' && p.ticks >= 0 {
			p.ticks++
			if p.ticks == 3 {
				p.fenced = !p.fenced
			}
		} else {
			p.ticks = -1
		}
	}
	return text
}
