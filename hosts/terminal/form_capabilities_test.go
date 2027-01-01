package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestOfflineFormCapabilities(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "form-capabilities", "--json"}); err != nil || !json.Valid(out.Bytes()) {
		t.Fatalf("form contract: %v %s", err, out)
	}
	c := mod.FormCapabilities()
	want, err := json.Marshal(c)
	if err != nil || !bytes.Equal(bytes.TrimSpace(out.Bytes()), want) {
		t.Fatalf("contract mismatch: %v %s", err, out)
	}
	out.Reset()
	if err := app.run([]string{"mod", "form-capabilities"}); err != nil || !strings.Contains(out.String(), "Form schema 1") {
		t.Fatalf("form summary: %v %s", err, out)
	}
	for _, part := range []string{"240 bytes per review question", strings.Join(c.FieldKinds, ", "), c.RenderAction, fmt.Sprintf("%d fields", c.MaxFields), fmt.Sprintf("%d options", c.MaxOptions), fmt.Sprintf("%d bytes", c.MaxTemplateBytes)} {
		if !strings.Contains(out.String(), part) {
			t.Errorf("missing %q in %q", part, out)
		}
	}
	if files, err := os.ReadDir(os.Getenv("HOME")); err != nil || len(files) != 0 {
		t.Fatalf("unexpected configuration: %v %v", files, err)
	}
}

func TestFormCapabilitiesUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "ferro-tui mod form-capabilities [--json]") {
		t.Error("missing form capabilities help", err)
	}
	for _, args := range [][]string{{"mod", "form-capabilities", "junk"}, {"mod", "form-capabilities", "--json", "--json"}} {
		out.Reset()
		if err := app.run(args); err == nil || out.Len() != 0 {
			t.Errorf("accepted %q", args)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "form-capabilities"}, {"mod", "form-capabilities", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("%q: lost writer error %v", args, err)
		}
	}
}
