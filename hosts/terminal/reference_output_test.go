package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestReferenceCapabilitiesInTerminal(t *testing.T) {
	var out bytes.Buffer
	if err := writeModCapabilities(&out, false); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{
		"navigate · workflow:<id> · schema 1 · render only",
		"navigate · dashboard:<id> · schema 2",
		"metrics · dashboard:<id> · schema 2 · 1 hop",
		"4 metric references", "3 metrics per reference",
	} {
		if !strings.Contains(out.String(), part) {
			t.Errorf("missing reference guidance %q", part)
		}
	}
}
