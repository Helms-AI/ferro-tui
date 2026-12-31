package studio

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Ferro limits the local history independently of the provider's context limit.
// Count role labels and separators too, so the serialized portion is bounded.
const historyBytes = 32000
const excerptGap = "\n[excerpt omitted]\n"

type historyLoss struct {
	omitted   int
	shortened bool
}

type historyWindow struct {
	start int
	historyLoss
}

func completeMessages(turns []turn) int {
	n := 0
	for i := range turns {
		if !turns[i].incomplete {
			n++
		}
	}
	return n
}

func historySpace(t *turn) int { return len(t.who) + 4 } // newline, role, colon and two newlines

func recentHistory(history []turn) historyWindow {
	chosen := historyWindow{start: len(history)}
	remaining := historyBytes
	for i := len(history) - 1; i >= 0; i-- {
		t := &history[i]
		if t.incomplete {
			continue
		}
		bytes := historySpace(t) + len(t.body)
		if bytes > remaining {
			if chosen.start == len(history) && historySpace(t)+len(excerptGap) < remaining {
				chosen.start = i
				chosen.shortened = true
			}
			break
		}
		chosen.start = i
		remaining -= bytes
	}
	chosen.omitted = completeMessages(history[:chosen.start])
	return chosen
}

// Preserve the beginning and conclusion of an oversized latest reply. Never
// split a UTF-8 code point or mutate the original transcript.
func historyExcerpt(body string, room int) string {
	usable := room - len(excerptGap)
	first, last := usable/2, len(body)-(usable-usable/2)
	for first > 0 && !utf8.RuneStart(body[first]) {
		first--
	}
	for last < len(body) && !utf8.RuneStart(body[last]) {
		last++
	}
	return body[:first] + excerptGap + body[last:]
}

// Failed exchanges stay in the transcript but never enter another request.
func appendHistory(b *strings.Builder, history []turn) {
	chosen := recentHistory(history)
	for _, h := range history[chosen.start:] {
		if h.incomplete {
			continue
		}
		body := h.body
		if chosen.shortened {
			body = historyExcerpt(body, historyBytes-historySpace(&h))
		}
		fmt.Fprintf(b, "\n%s:\n%s\n", h.who, body)
	}
}

// A running request retains the context decision made before its new prompt
// entered the transcript. Idle panes show what the next prompt will include.
type historyBudget struct {
	evicted int
	removed int // All transcript entries, including interrupted turns and past comparisons.
	sending historyLoss
}

func (b *historyBudget) trim(discarded []turn, start int) {
	b.removed += len(discarded)
	if start < len(discarded) {
		b.evicted += completeMessages(discarded[start:])
	}
}

func (b historyBudget) preview(history []turn) historyLoss {
	loss := recentHistory(history).historyLoss
	loss.omitted += b.evicted
	return loss
}

func (loss historyLoss) note(cols int) string {
	if loss.omitted == 0 && !loss.shortened {
		return ""
	}
	var parts []string
	if loss.omitted > 0 {
		noun := "messages"
		if loss.omitted == 1 {
			noun = "message"
		}
		parts = append(parts, fmt.Sprintf("%d earlier %s omitted", loss.omitted, noun))
	}
	if loss.shortened {
		parts = append(parts, "1 shortened")
	}
	label := "Context · " + strings.Join(parts, " · ")
	if width(label) <= cols {
		return label
	}
	if loss.omitted > 0 {
		parts[0] = fmt.Sprintf("%d omitted", loss.omitted)
	}
	label = strings.Join(parts, " · ")
	if width(label) <= cols {
		return label
	}
	if cols >= 15 {
		return "Context reduced"
	}
	return ""
}

func (p painter) historyHint(r rect, budget historyBudget, history []turn, busy bool) rect {
	if r.h <= 1 {
		return r
	}
	loss := budget.sending
	if !busy {
		loss = budget.preview(history)
	}
	if label := loss.note(r.w - 4); label != "" {
		p.line(r, r.h-1, label, p.Muted, p.Canvas, false)
		r.h--
	}
	return r
}
