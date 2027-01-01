package mod_test

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func BenchmarkDashboardTemplates(b *testing.B) {
	if _, err := mod.DashboardTemplates(); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := mod.DashboardTemplates(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFourStarterTabs(b *testing.B) {
	req := mod.StarterTabsRequest{Title: "Team desk", Templates: []string{"agent-monitor", "git-dashboard", "tool-readiness", "test-monitor"}}
	if _, err := mod.StarterTabs(req); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := mod.StarterTabs(req); err != nil {
			b.Fatal(err)
		}
	}
}

// Allow room for independent copies as the catalog grows. Repeated decoding
// and validation of all ten embedded templates took 762 allocations per call.
func TestDashboardTemplatesSteadyStateAllocations(t *testing.T) {
	const limit = 500
	allocs := testing.AllocsPerRun(50, func() {
		if templates, err := mod.DashboardTemplates(); err != nil || len(templates) == 0 {
			t.Fatal("missing bundled templates", err)
		}
	})
	if allocs > limit {
		t.Fatalf("DashboardTemplates used %.0f allocations per warm call, want at most %d", allocs, limit)
	}
}
