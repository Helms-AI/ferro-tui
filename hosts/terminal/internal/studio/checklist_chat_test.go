package studio

import (
	"strings"
	"testing"
)

func TestChatChecklistRendering(t *testing.T) {
	p := newPointerTest(t, "Chat")
	raw := "- [x] **Review** API\n- [ ] Test retries\n  - [X] Check logs\n- [x](https://example.org) Link\n\n3. [ ] Release\n\n~~~\n- [x] unchanged\n~~~"
	p.history = []turn{{who: "Codex", body: raw}}
	p.paint(p.screen)
	shown := screenText(p.screen)
	for _, want := range []string{"✓ Review API", "☐ Test retries", "✓ Check logs", "3. ☐ Release", "• x (https://example.org) Link", "- [x] unchanged"} {
		if !strings.Contains(shown, want) {
			t.Fatal("missing", want, shown)
		}
	}
	if strings.Contains(shown, "• ✓") || strings.Contains(shown, "• ☐") || p.history[0].body != raw {
		t.Fatal("duplicated marker or changed source")
	}
	rows := renderResponse("- [x] **Review** API response", 12)
	if len(rows) < 2 || rows[1].indent != 1 || rows[0].parts[1].ink&(muted|strong) != muted|strong {
		t.Fatal(rows)
	}
}
