package studio

import (
	"fmt"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func linkedCatalog(size int) *workspace {
	w := &workspace{}
	for i := 0; i < size; i++ {
		id := fmt.Sprintf("item-%04d", i)
		view := []mod.Component{{Kind: "navigate", Value: "runs.menu"}}
		for offset := 1; offset <= 4; offset++ {
			view = append(view, mod.Component{Kind: "navigate", Value: fmt.Sprintf("dashboard:item-%04d", (i+offset)%size)})
		}
		if i%10 == 0 {
			view = append(view, mod.Component{Kind: "navigate", Value: "dashboard:missing"})
		}
		m := mod.Manifest{ID: id, Name: id, SchemaVersion: 2, View: view}
		w.mods.entries = append(w.mods.entries, mod.Entry{Manifest: m, Path: id, Digest: id})
	}
	w.mods.catalogIndex()
	return w
}

func TestLinkScanAllocations(t *testing.T) {
	w := linkedCatalog(100)
	var refs []libraryRef
	count := testing.AllocsPerRun(5, func() { refs = w.dashboardsNeedingRepair() })
	if len(refs) != 10 || refs[9].id != "item-0090" {
		t.Fatal("wrong snapshot")
	}
	if count >= 100 {
		t.Fatalf("health check allocated %.0f times for 100 dashboards", count)
	}
}

func BenchmarkDashboardLinkScan(b *testing.B) {
	w := linkedCatalog(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(w.dashboardsNeedingRepair()) != 100 {
			b.Fatal("wrong result")
		}
	}
}

func TestLinkScanFreshness(t *testing.T) {
	w := linkedCatalog(10)
	target := &w.mods.entries[3]
	target.Disabled = true
	if got := len(w.dashboardsNeedingRepair()); got != 4 {
		t.Fatal(got)
	}
	target.Disabled = false
	if got := len(w.dashboardsNeedingRepair()); got != 1 {
		t.Fatal(got)
	}
	target.View = append(target.View, mod.Component{Kind: "navigate", Value: "workflow:item-0002"})
	if got := len(w.dashboardsNeedingRepair()); got != 2 {
		t.Fatal("mixed kinds conflated", got)
	}
}
