package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"testing"
)

func TestReverseScanAllocation(t *testing.T) {
	w := linkedCatalog(100)
	var found []libraryRef
	count := testing.AllocsPerRun(5, func() { found = w.dashboardsUsing("dashboard:missing") })
	if len(found) != 10 || found[9].id != "item-0090" {
		t.Fatal("wrong dashboard list")
	}
	if count >= 100 {
		t.Fatalf("allocated %.0f times for 100 dashboards", count)
	}
	w.mods.entries[3].View = []mod.Component{{Kind: "metrics", Value: "dashboard:missing"}}
	w.mods.entries[10].Disabled = true
	next := w.dashboardsUsing("dashboard:missing")
	if len(next) != 10 || next[1].id != "item-0003" || found[1].id != "item-0010" {
		t.Fatal("stale or overwritten usage list")
	}
}
func BenchmarkReverseScan(b *testing.B) {
	w := linkedCatalog(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(w.dashboardsUsing("dashboard:missing")) != 100 {
			b.Fatal("wrong result")
		}
	}
}
