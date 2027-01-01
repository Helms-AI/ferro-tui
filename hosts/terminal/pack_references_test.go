package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckPackLocalReferences(t *testing.T) {
	app, out := testCLI(t)
	path := filepath.Join(t.TempDir(), "private.json")
	const body = `{"pack_version":1,"dashboard_schema":2,"templates":[
 {"title":"Private board","view":[{"kind":"metrics","value":"dashboard:private"}]},
 {"title":"Other","view":[{"kind":"navigate","value":"dashboard:private"}]}]}`
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"mod", "check-pack", path}
	if err := app.run(args); err != nil || out.String() != "Valid dashboard pack · 2 templates\nLocal references · 1\nTarget registrations are not bundled.\n" {
		t.Errorf("expected count and registration warning without IDs, got %q (%v)", out.String(), err)
	}
	out.Reset()
	if err := app.run(append(args, "--json")); err != nil || out.String() != `{"valid":true,"templates":2,"local_references":1}`+"\n" {
		t.Errorf("expected counts only, got %q (%v)", out.String(), err)
	}
}
