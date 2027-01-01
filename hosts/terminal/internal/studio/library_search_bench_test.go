package studio

import (
	"fmt"
	"testing"
)

func librarySearchFixture(menu string) *workspace {
	w := &workspace{}
	w.menuAt(menu)
	w.mods.library = make([]libraryRef, 1000)
	for i := range w.mods.library {
		w.mods.library[i] = libraryRef{name: fmt.Sprintf("Engineering release review %04d", i), id: fmt.Sprintf("release-%04d", i)}
	}
	return w
}

func TestLibrarySearchWarmRedraw(t *testing.T) {
	for _, menu := range []string{dashboardLibrary, workflowLibrary} {
		t.Run(menu, func(t *testing.T) {
			w := librarySearchFixture(menu)
			for _, query := range []string{"RELEASE-0999", "no such entry"} {
				w.query.set(query)
				var rows []option
				var match bool
				allocs := testing.AllocsPerRun(5, func() { rows = w.options(); match = w.libraryMatch() })
				want := query == "RELEASE-0999"
				if match != want || want && (len(rows) != 1 || rows[0].detail != "release-0999") || !want && len(rows) != 0 {
					t.Fatal("search results and match indicator disagree", query)
				}
				if allocs >= 15 {
					t.Errorf("unchanged query %q used %.0f allocations per redraw, want fewer than 15", query, allocs)
				}
			}
		})
	}
}

func BenchmarkLibrarySearch(b *testing.B) {
	for _, menu := range []string{dashboardLibrary, workflowLibrary} {
		for _, tc := range []struct {
			name    string
			queries []string
		}{
			{"miss", []string{"no such entry"}},
			{"narrow", []string{"RELEASE-0999"}},
			{"changing", []string{"release-0999", "Review 099", "no such entry", "release-09"}},
		} {
			b.Run(menu+"/"+tc.name, func(b *testing.B) {
				w := librarySearchFixture(menu)
				w.query.set(tc.queries[0])
				w.options()
				w.libraryMatch()
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if len(tc.queries) > 1 {
						w.query.set(tc.queries[(i+1)%len(tc.queries)])
					}
					rows := w.options()
					if w.libraryMatch() != (len(rows) > 0) {
						b.Fatal("inconsistent filter")
					}
				}
			})
		}
	}
}
