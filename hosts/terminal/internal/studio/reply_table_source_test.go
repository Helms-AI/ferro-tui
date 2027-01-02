package studio

import (
	"slices"
	"strings"
	"testing"
)

func TestReplyTableSource(t *testing.T) {
	const literal = "  | **Service** | State |  \r\n  | :--- | ---: |\r\n  | \u6771\u4eac | &amp; |  \r\n  | http://host | _ready_ |  "
	const other = "A | B\n--- | ---\nx | y"
	for _, tc := range []struct{ body, want string }{
		{"private intro\r\n" + literal + "\r\n\r\nprivate outro", literal},
		{"~~~\n" + other + "\n~~~\n\n" + other, other},
		{"> A | B\n> --- | ---\n> x | y\n\n" + other + "\n", other},
		{other, other},
	} {
		got, err := replyTableSource(tc.body)
		if err != nil || got != tc.want {
			t.Errorf("lost original table bytes: %q, %v", got, err)
		}
	}
}

func TestReplyTableSourcePreservesRaggedRows(t *testing.T) {
	for _, row := range []string{"| one |", "| a | b | extra |", "| a \\| b | c |", "|"} {
		want := "| Name | State |\n| --- | --- |\n" + row
		got, err := replyTableSource("private intro\n\n" + want + "\n\nprivate outro")
		if err != nil || got != want {
			t.Errorf("source changed: %q %v", got, err)
			continue
		}
		if _, matched, err := parseTablePaste("Build a searchable table called Services\n" + got); !matched || err == nil {
			t.Error("ragged or escaped row accepted")
		}
	}
}

func TestReplyTableSourceRejects(t *testing.T) {
	const valid = "| A | B |\n| --- | --- |\n| x | y |"
	for _, body := range []string{"", "private prose", valid + "\n\n" + valid, "~~~\n" + valid + "\n~~~", "> | A | B |\n> | --- | --- |\n> | x | y |", "    | A | B |\n    | --- | --- |\n    | x | y |", strings.Repeat("x", 128<<10) + "\n\n" + valid, strings.Repeat("|", 65) + "\n\n" + valid} {
		got, err := replyTableSource(body)
		if got != "" || err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("unsafe or ambiguous result %q, %v", got, err)
		}
	}
}

func TestReplyTableSources(t *testing.T) {
	const a = "  | **Name** | Status | \r\n  | --- | --- |\r\n  | 日本 | &amp; |  "
	const b = "A | B\n--- | ---\nextra | cells | remain"
	body := "private introduction\n\n" + a + "\r\n\r\n~~~\n" + b + "\n~~~\n\n" + b + "\n\n> A | B\n> --- | ---\n> 1 | 2\n\n" + a
	got, err := replyTableSources(body)
	if err != nil || !slices.Equal(got, []string{a, b, a}) {
		t.Fatalf("lost order, repeated tables or literal source: %q, %v", got, err)
	}
}

func TestReplyTableSourcesLimits(t *testing.T) {
	const a = "Name | Status\n--- | ---\nDemo | Ready"
	full := strings.Repeat(a+"\n\n", 32)
	got, err := replyTableSources(full)
	if err != nil || len(got) != 32 || got[31] != a {
		t.Fatalf("expected 32 complete tables, got %d, %v", len(got), err)
	}
	for _, body := range []string{full + a, full + strings.Repeat("|", 65), full + strings.Repeat("x", 128<<10), "private prose", "~~~\n" + a + "\n~~~"} {
		if got, err := replyTableSources(body); err == nil || got != nil || strings.Contains(err.Error(), "private") {
			t.Errorf("invalid reply returned %d partial tables or unsafe error: %v", len(got), err)
		}
	}
}
