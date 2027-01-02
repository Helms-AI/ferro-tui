package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestModOutputCapabilities(t *testing.T) {
	c := mod.DashboardCapabilities()
	var out bytes.Buffer
	if err := writeModCapabilities(&out, false); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{
		fmt.Sprintf("Dashboard schema %d", c.SchemaVersion),
		strings.Join(c.Components, ", "), strings.Join(c.Bindings, ", "), strings.Join(c.Actions, ", "), strings.Join(c.Destinations, ", "),
		fmt.Sprintf("%d components", c.MaxComponents), fmt.Sprintf("depth %d", c.MaxDepth),
	} {
		if !strings.Contains(out.String(), part) {
			t.Errorf("missing %q in %q", part, out.String())
		}
	}
	out.Reset()
	if err := writeModCapabilities(&out, true); err != nil {
		t.Fatal(err)
	}
	want, err := json.Marshal(c)
	if err != nil || !bytes.Equal(bytes.TrimSpace(out.Bytes()), want) {
		t.Fatalf("expected capability contract, got %q (%v)", out.String(), err)
	}
}

func TestModOutputStaticChecks(t *testing.T) {
	for _, tc := range []struct {
		check mod.ManifestCheck
		parts []string
	}{
		{mod.ManifestCheck{Valid: true, SchemaVersion: 1, FieldCount: 4, CommandCount: 2}, []string{"Static check passed", "schema 1", "Fields    4", "Commands  2"}},
		{mod.ManifestCheck{Valid: true, SchemaVersion: 2, ComponentCount: 7, CommandCount: 0}, []string{"Static check passed", "schema 2", "Components  7", "Commands    0"}},
		{mod.ManifestCheck{Issue: "view[0].kind · unknown dashboard component"}, []string{"Static check failed", "view[0].kind · unknown dashboard component"}},
	} {
		var out bytes.Buffer
		if err := writeModCheck(&out, tc.check, false); err != nil {
			t.Fatal(err)
		}
		for _, part := range tc.parts {
			if !strings.Contains(out.String(), part) {
				t.Errorf("missing %q in %q", part, out.String())
			}
		}
		out.Reset()
		if err := writeModCheck(&out, tc.check, true); err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(tc.check)
		if err != nil || !bytes.Equal(bytes.TrimSpace(out.Bytes()), want) {
			t.Errorf("expected static report, got %q (%v)", out.String(), err)
		}
	}
}

type closedModOutput struct{}

func (closedModOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestModOutputErrors(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		if err := writeModCapabilities(closedModOutput{}, jsonMode); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("capabilities error %v", err)
		}
		for _, check := range []mod.ManifestCheck{{Valid: true}, {Issue: "Invalid manifest"}} {
			if err := writeModCheck(closedModOutput{}, check, jsonMode); !errors.Is(err, io.ErrClosedPipe) {
				t.Errorf("check error %v", err)
			}
		}
	}
}
