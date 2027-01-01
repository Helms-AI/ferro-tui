package studio

import (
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
