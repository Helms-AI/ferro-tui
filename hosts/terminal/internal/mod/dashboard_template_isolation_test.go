package mod

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"
)

func TestDashboardTemplateConcurrentIsolation(t *testing.T) {
	// Decode a separate baseline so a shared cache cannot corrupt expectations.
	baseline, err := decodeDashboardTemplates([]byte(dashboardTemplateSource))
	if err != nil {
		t.Fatal(err)
	}
	index := slices.IndexFunc(baseline, func(m Manifest) bool { return m.Title == "Project board" })
	if index < 0 {
		t.Fatal("missing nested Project board")
	}
	start := make(chan struct{})
	var workers sync.WaitGroup
	for i := range 8 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			title := fmt.Sprintf("Board %d", i)
			want := baseline[index]
			want.Title = title
			for _, key := range []string{"project-board", "Project board"} {
				templates, err := DashboardTemplates()
				if err != nil || !reflect.DeepEqual(templates, baseline) {
					t.Errorf("catalog changed for %s: %v", title, err)
					return
				}
				draft, err := BundledDraft(StarterRequest{SchemaVersion: 2, Template: key, Title: title})
				if err != nil || !reflect.DeepEqual(draft, want) {
					t.Errorf("draft changed for %s: %v", title, err)
					return
				}
				board := &templates[index]
				board.Title = title
				board.View[0].Children[0].Label = title
				board.View[0].Children[0].Children[0].Binding = title
				board.Commands[0].Label = title
				if !reflect.DeepEqual(draft, want) {
					t.Errorf("draft shared catalog storage for %s", title)
					return
				}
				draft.View[0].Children[1].Children[0].Binding = title
				draft.Commands[0].Action = title
			}
		}()
	}
	close(start)
	workers.Wait()
	if got, err := DashboardTemplates(); err != nil || !reflect.DeepEqual(got, baseline) {
		t.Fatal("catalog retained caller edits", err)
	}
	if got, err := BundledDraft(StarterRequest{SchemaVersion: 2, Template: "project-board"}); err != nil || !reflect.DeepEqual(got, baseline[index]) {
		t.Fatal("starter retained caller edits", err)
	}
}
