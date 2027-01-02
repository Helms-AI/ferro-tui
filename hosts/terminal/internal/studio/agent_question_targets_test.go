package studio

import (
	"maps"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func TestQuestionTargets(t *testing.T) {
	w := &workspace{agents: []agent.Provider{{ID: "ollama", Name: "Ollama"}, {ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}}
	w.draft.set("private draft")
	w.attachment = "private attachment"
	w.parallel.form.selected = map[string]bool{"codex": true}
	for _, tc := range []struct {
		names []string
		want  map[string]bool
	}{
		{nil, map[string]bool{"codex": true, "claude": true, "ollama": true}},
		{[]string{"CLAUDE Code", "coDeX"}, map[string]bool{"claude": true, "codex": true}},
		{[]string{"Claude"}, map[string]bool{"claude": true}},
		{[]string{"oLLaMa"}, map[string]bool{"ollama": true}},
	} {
		got, err := w.questionTargets(tc.names)
		if err != nil || !maps.Equal(got, tc.want) {
			t.Fatalf("expected %v, got %v, %v", tc.want, got, err)
		}
		got["private"] = true
	}
	if w.parallel.threads != nil || w.parallel.events != nil || !maps.Equal(w.parallel.form.selected, map[string]bool{"codex": true}) || w.draft.text() != "private draft" || w.attachment != "private attachment" {
		t.Fatal("lookup mutated workspace")
	}
}

func TestQuestionTargetsGuards(t *testing.T) {
	for _, tc := range []struct {
		name  string
		names []string
	}{
		{"unknown", []string{"Codex", "private\x1b"}},
		{"missing", []string{"Codex", "Ollama"}},
		{"blank", []string{" "}},
		{"duplicate", []string{"Codex", "CODEX"}},
		{"aliases", []string{"Claude", "CLAUDE CODE"}},
		{"working", []string{"Codex", "Claude Code"}},
		{"stopping", []string{"Claude"}},
		{"none idle", nil},
		{"none installed", nil},
		{"ambiguous installation", []string{"Codex"}},
		{"display spoof", []string{"Claude"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &workspace{agents: []agent.Provider{{ID: "codex", Name: "Codex", Path: "/private"}, {ID: "claude", Name: "Claude Code"}}}
			switch tc.name {
			case "none installed":
				w.agents = nil
			case "none idle", "working", "stopping":
				w.parallel.threads = map[string]*agentThread{"claude": {cancel: func() { t.Fatal("cancelled working request") }, stopped: tc.name == "stopping"}}
				if tc.name == "none idle" {
					w.parallel.threads["codex"] = &agentThread{cancel: func() {}}
				} else {
					got, err := w.questionTargets(nil)
					if err != nil || !maps.Equal(got, map[string]bool{"codex": true}) {
						t.Fatal("expected only idle agent", got, err)
					}
				}
			case "ambiguous installation":
				w.agents = append(w.agents, w.agents[0])
			case "display spoof":
				w.agents[1] = agent.Provider{ID: "private", Name: "Claude"}
			}
			count := len(w.parallel.threads)
			got, err := w.questionTargets(tc.names)
			if err == nil || got != nil || err.Error() == "" || len(err.Error()) > 96 || strings.Contains(strings.ToLower(err.Error()), "private") || strings.ContainsAny(err.Error(), "\n\x1b") {
				t.Fatal("expected safe failure with no partial selection", got, err)
			}
			if len(w.parallel.threads) != count || w.parallel.events != nil || w.notice != "" || w.menu != "" {
				t.Fatal("failed lookup changed workspace")
			}
		})
	}
}
