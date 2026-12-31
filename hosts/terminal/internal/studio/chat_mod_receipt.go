package studio

import (
	"slices"
	"strings"
)

// A local receipt belongs to the screen, never to an agent turn. The anchor
// follows the conversation's bounded history even after later follow-ups.
type modReceipt struct {
	after                   int
	label, outcome, preview string
}

func (w *workspace) beginModReceipt(r *chatModReview) *modReceipt {
	label := r.entry.Name
	if r.command.Label != label {
		label += " → " + r.command.Label
	}
	receipt := &modReceipt{after: len(w.history), label: label, outcome: "Running"}
	w.chat.receipts = append(w.chat.receipts, receipt)
	return receipt
}

func (w *workspace) trimModReceipts(removed int) {
	if removed <= 0 {
		return
	}
	w.chat.receipts = slices.DeleteFunc(w.chat.receipts, func(r *modReceipt) bool {
		r.after -= removed
		return r.after <= 0
	})
}

func (r *modReceipt) rendered(body string) {
	r.outcome = "Rendered"
	// A local template may contain arbitrary data. Display its first line as
	// plain text without interpreting code fences, links or terminal controls.
	first, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	r.preview = fit(clean(strings.TrimLeft(first, "# ")), 100)
}

func (f *textFlow) modReceipts(receipts []*modReceipt, after int) []*modReceipt {
	for len(receipts) > 0 && receipts[0].after == after {
		r := receipts[0]
		receipts = receipts[1:]
		status := muted
		if r.outcome == "Failed" || r.outcome == "Timed out" {
			status = warning
		}
		f.write("", "", spans{{"Ferro · Local", strong | muted}, {"   " + r.outcome, status}})
		f.plain(r.label)
		if r.preview != "" {
			f.plain(r.preview)
		}
		f.blank()
	}
	return receipts
}
