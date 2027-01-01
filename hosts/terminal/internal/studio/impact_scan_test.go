package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const impactScanSummary = "Available dashboards · item-0001, item-0002, item-0003 +996 more"

func impactScanCatalog() *workspace {
	w := linkedCatalog(1000)
	for i := range w.mods.entries {
		e := &w.mods.entries[i]
		e.View = append(e.View, mod.Component{Kind: "metrics", Value: "dashboard:item-0000"})
	}
	return w
}

func TestDashboardImpactScanAllocations(t *testing.T) {
	w := impactScanCatalog()
	target := w.mods.entries[0]
	var summary string
	count := testing.AllocsPerRun(5, func() { summary = w.dashboardImpact(target) })
	if summary != impactScanSummary {
		t.Fatalf("unexpected impact summary %q", summary)
	}
	if count >= 100 {
		t.Fatalf("impact scan allocated %.0f times for 1000 dashboards, want fewer than 100", count)
	}
}

func BenchmarkDashboardImpactScan(b *testing.B) {
	w := impactScanCatalog()
	target := w.mods.entries[0]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if w.dashboardImpact(target) != impactScanSummary {
			b.Fatal("incorrect dashboard impact summary")
		}
	}
}
