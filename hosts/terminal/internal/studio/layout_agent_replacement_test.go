package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func TestReplaceLayoutAgent(t *testing.T) {
	w := workspace{agents: []agent.Provider{{ID: "codex", Name: "private", Path: "/private"}}}
	state := &paneState{query: "private query"}
	n := node{Split: "row", Ratio: 39, state: state, A: &node{Pane: "agent", Agent: "claude", state: state}, B: &node{Pane: "panel", Title: "Review", Items: []item{{Label: "Agent", Value: "claude"}}, state: state}}
	got, count, err := w.replaceLayoutAgent(n, "claude", "codex")
	if err != nil || count != 1 || got.A.Agent != "codex" || got.B.Items[0].Value != "claude" || got.Ratio != 39 {
		t.Fatal("wrong repaired copy", count, err)
	}
	if got.state != nil || got.A.state != nil || got.B.state != nil || w.parallel.threads != nil {
		t.Fatal("carried private state or opened a session")
	}
	got.B.Items[0].Value = "edited"
	if n.A.Agent != "claude" || n.A.state != state || n.B.Items[0].Value != "claude" {
		t.Fatal("modified the source")
	}
}

func TestReplaceLayoutAgentRejects(t *testing.T) {
	codex := agent.Provider{ID: "codex", Path: "/private"}
	claude := agent.Provider{ID: "claude"}
	w := workspace{agents: []agent.Provider{codex}}
	source := node{Pane: "agent", Agent: "claude"}
	pair := func(other node) node { return node{Split: "row", Ratio: 50, A: &source, B: &other} }
	reject := func(reason string, n node, from, to string) {
		t.Helper()
		got, count, err := w.replaceLayoutAgent(n, from, to)
		if err == nil || strings.Contains(err.Error(), "private") || count != 0 || !reflect.DeepEqual(got, node{}) {
			t.Errorf("%s accepted or leaked partial state: count %d, err %v", reason, count, err)
		}
	}
	reject("same ID", source, "claude", "claude")
	reject("uninstalled", source, "claude", "ollama")
	reject("missing source", source, "ollama", "codex")
	reject("missing ID", node{Pane: "agent"}, "", "codex")
	reject("existing destination", pair(node{Pane: "agent", Agent: "codex"}), "claude", "codex")
	reject("repeated source", pair(source), "claude", "codex")
	reject("invalid tree", node{Split: "column", A: &source}, "claude", "codex")
	reject("unsupported action", pair(node{Pane: "panel", Title: "Tools", Items: []item{{Label: "Private", Action: "capture"}}}), "claude", "codex")
	w.agents = []agent.Provider{codex, claude}
	reject("installed source", source, "claude", "codex")
	w.agents = []agent.Provider{codex, codex}
	reject("ambiguous installation", source, "claude", "codex")
	w.agents = []agent.Provider{{ID: "private"}}
	reject("unknown installed ID", source, "claude", "private")
	w.agents = []agent.Provider{codex}
	w.prefs.Panes = map[string]paneBinding{"agent": {Dashboard: "pulse", Path: "/private"}}
	reject("bound", source, "claude", "codex")
	w.prefs.Panes["agent"] = paneBinding{Disabled: true}
	reject("disabled", source, "claude", "codex")
}
