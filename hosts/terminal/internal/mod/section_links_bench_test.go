package mod

import (
	"fmt"
	"testing"
)

func BenchmarkSectionLinks(b *testing.B) {
	current := []Component{{Kind: "navigate", Value: "layouts.saved"}}
	var incoming []Component
	for i := range 60 {
		incoming = append(incoming, Component{Kind: "navigate", Value: fmt.Sprintf("workflow:brief-%d", i)})
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := checkSectionLinks(current, incoming); err != nil {
			b.Fatal(err)
		}
	}
}
