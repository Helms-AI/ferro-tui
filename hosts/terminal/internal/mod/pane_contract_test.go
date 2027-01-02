package mod_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestPaneCapabilities(t *testing.T) {
	want := mod.PaneContract{Version: 1, Slots: []mod.PaneSlot{
		{ID: "tools", Label: "Tools", DashboardSchema: 2},
		{ID: "output", Label: "Output", DashboardSchema: 2},
		{ID: "panel", Label: "Dashboard", DashboardSchema: 2},
		{ID: "files", Label: "Project", DashboardSchema: 2},
		{ID: "source", Label: "Source", DashboardSchema: 2},
		{ID: "chat", Label: "Chat", DashboardSchema: 2},
		{ID: "agent", Label: "Comparison", DashboardSchema: 2},
		{ID: "status", Label: "Status", DashboardSchema: 2, FormSchema: 1},
		{ID: "review", Label: "Review", DashboardSchema: 2},
	}}
	got := mod.PaneCapabilities()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected pane contract: %+v", got)
	}
	for _, slot := range got.Slots {
		for _, version := range []int{-1, 0, 1, 2, 3} {
			accepted := version == 2 || version == 1 && slot.ID == "status"
			if slot.Accepts(version) != accepted {
				t.Errorf("%s schema %d: wanted acceptance %v", slot.ID, version, accepted)
			}
		}
	}
	got.Slots[0] = mod.PaneSlot{}
	if !reflect.DeepEqual(mod.PaneCapabilities(), want) {
		t.Fatal("caller changed the host contract")
	}
}

func TestPaneContractJSON(t *testing.T) {
	wire, err := json.Marshal(mod.PaneContract{Version: 1, Slots: []mod.PaneSlot{
		{ID: "tools", Label: "Tools", DashboardSchema: 2},
		{ID: "status", Label: "Status", DashboardSchema: 2, FormSchema: 1},
	}})
	const want = `{"version":1,"slots":[{"id":"tools","label":"Tools","dashboard_schema":2},{"id":"status","label":"Status","dashboard_schema":2,"form_schema":1}]}`
	if err != nil || string(wire) != want {
		t.Fatalf("pane JSON: %s %v", wire, err)
	}
}
