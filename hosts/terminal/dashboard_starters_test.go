package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestDashboardStartersCLI(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "dashboard-starters", "--json"}); err != nil {
		t.Fatal(err)
	}
	type starter struct {
		ID              string `json:"id"`
		Title           string `json:"title"`
		Prompt          string `json:"prompt"`
		SuppliesMetrics *bool  `json:"supplies_metrics"`
	}
	type catalog struct {
		Version         int       `json:"version"`
		DashboardSchema int       `json:"dashboard_schema"`
		Starters        []starter `json:"starters"`
	}
	var c catalog
	dec := json.NewDecoder(out)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil || c.Version != 1 || c.DashboardSchema != 2 || len(c.Starters) < 10 {
		t.Fatal("invalid starter report", err)
	}
	out.Reset()
	if err := app.run([]string{"mod", "dashboard-starters"}); err != nil {
		t.Fatal(err)
	}
	for _, s := range c.Starters {
		if s.SuppliesMetrics == nil || s.Prompt != "Preview dashboard template "+s.Title || !strings.Contains(out.String(), s.Prompt) || !strings.Contains(out.String(), s.ID) {
			t.Fatal("incomplete starter", s)
		}
	}
	for _, dir := range []string{".", os.Getenv("HOME")} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("unexpected files", err)
		}
	}
	out.Reset()
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "mod dashboard-starters [--json]") {
		t.Fatal("missing help")
	}
	out.Reset()
	if err := app.run([]string{"mod", "dashboard-starters", "extra"}); err == nil || !strings.Contains(err.Error(), "mod dashboard-starters") || out.Len() != 0 {
		t.Fatal("missing usage error")
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "dashboard-starters"}, {"mod", "dashboard-starters", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("lost output error", err)
		}
	}
}
