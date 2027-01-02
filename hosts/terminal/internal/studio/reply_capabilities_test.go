package studio

import (
	"strings"
	"testing"
)

func TestAvailableReplyDesigns(t *testing.T) {
	const table = "| Name | Status |\n| --- | --- |\n| API | Ready |"
	const ragged = "Name | Status\n--- | ---\nAPI | Ready | extra"
	const list = "- [ ] Review API\n- [X] Build"
	const duplicate = "- [x] Review API\n- [ ] REVIEW api"
	for _, tc := range []struct {
		name, body       string
		table, checklist bool
	}{
		{"plain", "Just a reply", false, false},
		{"table", table, true, false},
		{"invalid first", ragged + "\n\n" + table, true, false},
		{"checklist", list, false, true},
		{"ordered lowercase", "1. [x] Review", false, true},
		{"both", table + "\n\n" + list, true, true},
		{"ragged", ragged + "\n\n" + list, false, true},
		{"ambiguous tasks", table + "\n\n" + duplicate, true, false},
		{"fenced", "~~~\n" + table + "\n\n" + list + "\n~~~", false, false},
		{"multiple lists", list + "\n\nSeparate\n\n" + list, false, false},
		{"reference", "- [x] reference\n\n[x]: https://example.org", false, false},
		{"oversized", strings.Repeat("x", 128<<10) + "\n\n" + table + "\n\n" + list, false, false},
		{"excess tables", strings.Repeat(table+"\n\n", 33) + list, false, true},
		{"too many pipes", strings.Repeat("|", 65) + "\n\n" + table + "\n\n" + list, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := replyCapabilities{table: tc.table, checklist: tc.checklist}
			if got := availableReplyDesigns(tc.body); got != want {
				t.Fatalf("got %+v want %+v", got, want)
			}
		})
	}
}

func TestAvailableReplyDesignsPlainText(t *testing.T) {
	text := strings.Repeat("Review [docs](guide) | Sample\n", 100)
	if got := testing.AllocsPerRun(50, func() { _ = availableReplyDesigns(text) }); got != 0 {
		t.Fatalf("plain reply used %.0f allocations", got)
	}
}
