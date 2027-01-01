package studio

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestThemeCatalog(t *testing.T) {
	snapshot := mod.HostContracts()
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var catalog map[string]json.RawMessage
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	raw, ok := catalog["themes"]
	if !ok {
		t.Fatal("missing themes in serialized Mod contracts")
	}
	var themes map[string]json.RawMessage
	if err := json.Unmarshal(raw, &themes); err != nil {
		t.Fatal(err)
	}
	if len(themes) != 2 || string(themes["version"]) != "1" {
		t.Fatalf("unexpected theme contract %s", raw)
	}
	var rows []map[string]string
	if err := json.Unmarshal(themes["themes"], &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(spec.Themes) {
		t.Fatalf("got %d themes, want %d", len(rows), len(spec.Themes))
	}
	w := fixture(t)
	original := w.prefs.Theme
	for i, p := range spec.Themes {
		row := rows[i]
		if !reflect.DeepEqual(row, map[string]string{"id": p.ID, "name": p.Name}) {
			t.Fatalf("expected only id and name at theme %d, got %v", i, row)
		}
		w.previewTheme(row["id"], "")
		options := w.options()
		if w.menu != themeMenu || w.choice != i || i >= len(options) || options[i].label != p.Name || w.displayPalette().ID != p.ID || w.prefs.Theme != original {
			t.Fatalf("preview did not select %s at row %d without applying", p.ID, i)
		}
		keyboard(w, tcell.KeyEscape)
	}
	// Decode into the existing snapshot to exercise reuse of its backing slice.
	defer func() {
		if err := json.Unmarshal(data, &snapshot); err != nil {
			t.Error(err)
		}
	}()
	if err := json.Unmarshal([]byte(`{"themes":{"themes":[{"id":"changed","name":"Changed"}]}}`), &snapshot); err != nil {
		t.Fatal(err)
	}
	fresh, err := json.Marshal(mod.HostContracts())
	if err != nil {
		t.Fatal(err)
	}
	if string(fresh) != string(data) {
		t.Fatal("editing a theme snapshot changed the host catalog")
	}
}
