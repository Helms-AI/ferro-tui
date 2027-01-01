package studio

import (
	"strings"
	"testing"
)

func TestWrapOversizedClusterProgress(t *testing.T) {
	if width("⸻") <= 2 {
		t.Skip("font width fits")
	}
	parts := wrap("ab⸻cd", 2)
	if strings.Join(parts, "") != "ab…cd" {
		t.Fatal(parts)
	}
	for _, line := range parts {
		if width(line) > 2 {
			t.Fatal(line)
		}
	}
}
