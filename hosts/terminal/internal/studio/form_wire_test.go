package studio

import (
	"context"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"strings"
	"testing"
)

func TestGeneratedFormCannotSpecifyDefaults(t *testing.T) {
	for _, value := range []string{`"sample"`, `""`, `null`} {
		source := `{"title":"Review","fields":[{"id":"owner","label":"Owner","kind":"text","default":` + value + `}],"template":"{owner}","button":"Show"}`
		if m, err := decodeModDesign(source); err == nil || len(m.Fields) != 0 || strings.Contains(err.Error(), "sample") {
			t.Fatalf("unexpected generated default %s", value)
		}
	}
}

func TestFormPromptAdvertisesTemplateBound(t *testing.T) {
	request, err := draftPrompt("Create a list", nil)
	if err != nil || !strings.Contains(request, "8192") || !strings.Contains(request, "64") {
		t.Fatal("missing actual template or options limit")
	}
}

func TestOnlyCanonicalFormKeys(t *testing.T) {
	source := `{"title":"Review","fieldſ":[{"id":"owner","label":"Owner","kind":"text"}],"template":"{owner}","button":"Show"}`
	if _, err := decodeModDesign(source); err == nil {
		t.Fatal("accepted noncanonical provider field key")
	}
}

func TestFormStreamRejectsOversizeChunk(t *testing.T) {
	_, err := generateDesign(t.Context(), agent.Request{}, func(_ context.Context, _ agent.Request, emit func(string)) error {
		emit(validDesign)
		emit(strings.Repeat(" ", 1<<20))
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "16 KiB") {
		t.Fatal("missing size guidance", err)
	}
}
