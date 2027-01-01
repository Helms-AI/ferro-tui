package studio

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardRequestIntent(t *testing.T) {
	for _, s := range []string{"Project Pulse", "team dashboard", "Show a table", "project metrics", "add tabs"} {
		p, err := draftPrompt(s, nil)
		if err != nil || !strings.Contains(p, `"view"`) || !strings.Contains(p, "workspace.files") || !strings.Contains(p, s) {
			t.Errorf("missing dashboard instructions for %q", s)
		}
	}
	for _, s := range []string{"a checklist", "a form with a button", "a selection list", "a timetable"} {
		if p, err := draftPrompt(s, nil); err != nil || p != designPrompt+s {
			t.Errorf("changed form request %q", s)
		}
	}
}

const requestPulsePrefix = `{"title":"Pulse","view":[{"kind":"group","label":"Stats","children":[{"kind":"metric","label":"Files","binding":"workspace.files"}]}`
const requestPulseDesign = requestPulsePrefix + `,{"kind":"button","label":"Check","action":"check"}]}`

func TestDashboardRequestStreaming(t *testing.T) {
	prompt, err := draftPrompt("build dashboard", nil)
	if err != nil {
		t.Fatal(err)
	}
	progress := make(chan mod.Manifest, 2)
	release := make(chan struct{})
	finishPreview := make(chan struct{})
	defer close(release)
	req := agent.Request{Prompt: prompt, Dir: t.TempDir()}
	replies := requestDraft(t.Context(), req, func(ctx context.Context, r agent.Request, emit func(string)) error {
		if r.Dir == req.Dir || r.Dir == "" {
			t.Error("no disposable workspace")
		}
		for _, b := range []byte(requestPulsePrefix) {
			emit(string([]byte{b}))
		}
		select {
		case <-release:
			return ctx.Err()
		case <-ctx.Done():
			return ctx.Err()
		case <-finishPreview:
		}
		emit(requestPulseDesign[len(requestPulsePrefix):])
		return nil
	}, progress)
	select {
	case m := <-progress:
		if len(m.View) != 1 || len(m.View[0].Children) != 1 || m.View[0].Children[0].Binding != "workspace.files" {
			t.Fatal("incomplete group")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("missing intermediate preview")
	}
	close(finishPreview)
	select {
	case reply := <-replies:
		if reply.err != nil || len(reply.proposal.View) != 2 {
			t.Fatal("missing final dashboard", reply.err)
		}
		m := reply.proposal
		m.ID, m.Name, m.Menu = "private-id", "Private Name", "Private Menu"
		p, err := draftPrompt("Add a trend", &m)
		if err != nil || strings.Contains(strings.ToLower(p), "private") || !strings.Contains(p, "full replacement") || !strings.Contains(p, `"title":"Pulse"`) {
			t.Fatal("wrong revision prompt", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("missing dashboard reply")
	}
}

func TestDashboardRequestRejectsAmbiguousInput(t *testing.T) {
	for _, bad := range []string{
		strings.Replace(requestPulseDesign, `"title"`, `"title":"Extra","title"`, 1),
		strings.Replace(requestPulseDesign, `"kind"`, `"kind":"text","kind"`, 1),
		strings.Replace(requestPulseDesign, `"binding"`, `"Binding"`, 1),
		strings.Replace(requestPulseDesign, `"view"`, `"template":"x","view"`, 1),
		strings.Replace(requestPulseDesign, `"group"`, `"group","program":"sh"`, 1),
		strings.Replace(requestPulseDesign, `"check"`, `"exec"`, 1),
		strings.Replace(requestPulseDesign, `"check"`, `"check","binding":null`, 1),
		strings.Replace(requestPulseDesign, "Pulse", "bad\xff", 1),
		requestPulseDesign + requestPulseDesign, requestPulsePrefix, validDesign, strings.Repeat(" ", 16384) + requestPulseDesign,
	} {
		if _, err := decodeDashboardDesign(bad); err == nil {
			t.Fatalf("accepted %.80s", bad)
		}
	}
}

func TestDashboardRequestInvalidTailStaysProvisional(t *testing.T) {
	prompt, err := draftPrompt("a dashboard", nil)
	if err != nil {
		t.Fatal(err)
	}
	progress := make(chan mod.Manifest, 2)
	replies := requestDraft(t.Context(), agent.Request{Prompt: prompt}, func(ctx context.Context, r agent.Request, emit func(string)) error {
		emit(`{"title":"Pulse","view":[{"kind":"text","value":"A }] \`)
		emit(`"quote\": ✓"},{"kind":"button","action":"exec"}]}`)
		return nil
	}, progress)
	select {
	case reply := <-replies:
		if reply.err == nil || reply.proposal.Title != "" || len(progress) != 1 {
			t.Fatal("invalid tail must not advance or commit preview")
		}
		got := <-progress
		if len(got.View) != 1 || got.View[0].Value != `A }] "quote": ✓` {
			t.Fatal("incorrect string boundaries")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("invalid stream blocked")
	}
}

func TestDashboardRequestAdvertisesHostContract(t *testing.T) {
	saved, err := decodeDashboardDesign(requestPulseDesign)
	if err != nil {
		t.Fatal(err)
	}
	contract := mod.DashboardCapabilities()
	for _, current := range []*mod.Manifest{nil, &saved} {
		prompt, err := draftPrompt("Build a dashboard", current)
		if err != nil {
			t.Fatal(err)
		}
		for _, rule := range []string{
			fmt.Sprintf("Dashboard schema %d", contract.SchemaVersion),
			fmt.Sprintf("1–%d components total, at most %d levels", contract.MaxComponents, contract.MaxDepth),
			"Allowed kinds: " + strings.Join(contract.Components, ", ") + ".",
			"metric: choose one binding from " + strings.Join(contract.Bindings, ", ") + ".",
			"button: choose one action from " + strings.Join(contract.Actions, ", ") + ".",
			"Preview never executes buttons.",
		} {
			if !strings.Contains(prompt, rule) {
				t.Errorf("dashboard prompt missing %q", rule)
			}
		}
	}
}
