package mod_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardPackReferenceCount(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir)
	t.Chdir(dir)
	const first = `{"title":"Private layout","view":[
 {"kind":"navigate","value":"theme:cobalt"},
 {"kind":"navigate","value":"agents.menu"},
 {"kind":"text","value":"workflow:private-text"},
 {"kind":"group","label":"Group","children":[
 {"kind":"metrics","value":"dashboard:private"},
 {"kind":"navigate","value":"dashboard:private"},
 {"kind":"navigate","value":"workflow:private"}]}]}`
	const second = `{"title":"Other","view":[{"kind":"tabs","children":[
 {"kind":"group","label":"First","children":[{"kind":"navigate","value":"workflow:private"}]},
 {"kind":"group","label":"Second","children":[{"kind":"navigate","value":"dashboard:private"},{"kind":"metrics","value":"dashboard:private-extra"}]}]}]}`
	array := "[" + first + "," + second + "]"
	for _, body := range []string{array, packHeader + array + "}"} {
		report, err := mod.CheckDashboardPack(packFile(t, body))
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(report)
		if err != nil || string(data) != `{"valid":true,"templates":2,"local_references":3}` {
			t.Errorf("expected only template and distinct local target counts, got %s (%v)", data, err)
		}
	}
	report, err := mod.CheckDashboardPack(packFile(t, "["+first+","+first+"]"))
	if err == nil || report.Valid {
		t.Fatal("expected duplicate title rejection")
	}
	data, err := json.Marshal(report)
	if err != nil || strings.Contains(string(data), "local_references") || strings.Contains(strings.ToLower(string(data)), "private") {
		t.Fatal("invalid pack disclosed partial results", err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal("check created runtime state", err)
	}
}
