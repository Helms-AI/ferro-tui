package studio

import "testing"

func TestTaskRowLabel(t *testing.T) {
	for _, tc := range []struct {
		title string
		cols  int
		want  string
	}{
		{"Review API", 10, "Review API"},
		{"Review API-123", 9, "Revi…-123"},
		{"Review API-123", 2, "…3"},
		{"Review API-123", 1, "…"},
		{"Review API-123", 0, ""},
		{"Review API-123", -2, ""},
		{"👩‍💻Review東京", 5, "👩‍💻…京"},
		{"Review API👩‍💻", 4, "R…👩‍💻"},
		{"Review API東", 3, "…東"},
		{"e\u0301Review e\u0301", 3, "e\u0301…e\u0301"},
	} {
		if got := taskRowLabel(tc.title, tc.cols); got != tc.want || width(got) > max(tc.cols, 0) {
			t.Errorf("%q at %d got %q want %q", tc.title, tc.cols, got, tc.want)
		}
	}
}
