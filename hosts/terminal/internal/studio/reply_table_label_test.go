package studio

import "testing"

func TestReplyTableLabel(t *testing.T) {
	for _, tc := range []struct {
		index              int
		raw, label, detail string
	}{
		{0, "| Service | Owner |\n|---|---|\n|Private|Secret|\n|A|B|\n|C|D|", "Service · Owner", "Table 1 · 3 rows"},
		{1, "Équipe | 東京\r\n:--- | ---:\r\nPrivate | \x1b[31mSecret\r\n", "Équipe · 東京", "Table 2 · 1 row"},
		{2, "| Name |\n|---|", "Name", "Table 3 · 0 rows"},
		{3, "", "Table 4", "Table 4 · 0 rows"},
		{4, "No header\n|---|\n|Private|", "Table 5", "Table 5 · 1 row"},
		{5, "|Name||\n|---|---|\n|Private|Secret|", "Table 6", "Table 6 · 1 row"},
		{6, "|Name\u202e|\n|---|\n|Private|", "Table 7", "Table 7 · 1 row"},
		{7, "|Name\x1b[31m|\n|---|\n|Private|", "Table 8", "Table 8 · 1 row"},
	} {
		if label, detail := replyTableLabel(tc.index, tc.raw); label != tc.label || detail != tc.detail {
			t.Errorf("table %d got %q %q, want %q %q", tc.index+1, label, detail, tc.label, tc.detail)
		}
	}
}
