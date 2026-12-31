package studio

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMarkdownConversation(t *testing.T) {
	p := newPointerTest(t, "Chat")
	raw := "## Next steps\n\n**Inspect** *one* `main.ferro` &amp; decide.\n\n> Check this file.\n\n3. Run tests\n4. [Guide](https://example.org/doc)\n\n- Keep changes\n\n```diff\n+**literal**\n-  old\n```"
	p.history = []turn{{who: "You", body: "**My question**"}, {who: "Codex", body: raw}}
	p.paint(p.screen)
	shown := screenText(p.screen)
	for _, want := range []string{"**My question**", "Next steps", "Inspect one main.ferro & decide.", "│ Check this file.", "3. Run tests", "4. Guide", "https://example.org/doc", "• Keep changes", "+**literal**", "-  old"} {
		if !strings.Contains(shown, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, marker := range []string{"## Next steps", "**Inspect**", "`main.ferro`", "[Guide]", "```diff"} {
		if strings.Contains(shown, marker) {
			t.Errorf("exposed Markdown punctuation %q", marker)
		}
	}
	if p.history[1].body != raw || !strings.Contains(p.prompt("follow-up"), raw) || p.proposal.kind != "" {
		t.Fatal("formatting changed data or parsed a proposal")
	}
	cells, width, _ := p.screen.GetContents()
	for y, row := range strings.Split(shown, "\n") {
		if x := strings.Index(row, "Inspect one"); x >= 0 {
			_, _, style := cells[y*width+x].Style.Decompose()
			_, _, em := cells[y*width+x+len("Inspect ")].Style.Decompose()
			_, bg, _ := cells[y*width+x+len("Inspect one ")].Style.Decompose()
			if style&tcell.AttrBold == 0 || em&tcell.AttrItalic == 0 || bg == tcell.GetColor(p.prefs.palette().Canvas) {
				t.Error("missing inline styles")
			}
		}
	}
}
func TestMarkdownSideAndStream(t *testing.T) {
	p := comparison(t)
	raw := "**Diagnosis** — unresolved identifier\n\n```ferro-action\ncheck\n```"
	p.parallel.session("codex").history = []turn{{who: "Codex", body: raw}}
	s := p.parallel.session("claude")
	s.request.text = "My **question**"
	s.cancel = func() {}
	for _, chunk := range []string{"# Try\n\n`", "``diff\n+**raw**", "\n```"} {
		p.parallel.receive(agentEvent{id: "claude", chunk: chunk})
		p.paint(p.screen)
		shown := screenText(p.screen)
		if !strings.Contains(shown, "My **question**") || !strings.Contains(shown, "Diagnosis") || !strings.Contains(shown, "ferro-action") || strings.Contains(shown, "**Diagnosis**") || strings.Contains(shown, "# Try") {
			t.Fatal("side pane formatting", shown)
		}
		if s.live.Len() > 18 && !strings.Contains(shown, "+**raw**") {
			t.Fatal("code formatted as prose", shown)
		}
	}
	s.stop()
	p.parallel.receive(agentEvent{id: "claude", done: true})
	p.paint(p.screen)
	if shown := screenText(p.screen); !strings.Contains(shown, "Incomplete") || !strings.Contains(shown, "+**raw**") || p.proposal.kind != "" || p.busy != "" {
		t.Fatal("interrupted Markdown changed workflow", shown)
	}
	if p.parallel.session("codex").history[0].body != raw {
		t.Fatal("side reply mutated")
	}
	if strings.Contains((sideRequest{text: "Question"}).prompt(nil), "Give advice in plain text") {
		t.Fatal("side agents are instructed to avoid Markdown")
	}
}
func TestMarkdownTableReflows(t *testing.T) {
	p := newPointerTest(t, "Chat")
	p.history = []turn{{who: "Codex", body: "| Language | File name |\n|:---|---:|\n| Go | **settings.go** |\n| Ferro | src/example/library/main.ferro |"}}
	p.paint(p.screen)
	shown := screenText(p.screen)
	if strings.Contains(shown, "|:---") || strings.Contains(shown, "**settings.go**") || !strings.Contains(shown, " │ ") {
		t.Error("unformatted table", shown)
	}
	p.screen.SetSize(40, 22)
	p.paint(p.screen)
	shown = screenText(p.screen)
	if !strings.Contains(shown, "Language: Ferro") || !strings.Contains(shown, "File name: settings.go") || !strings.Contains(shown, "main.ferro") {
		t.Error("lost narrow table values", shown)
	}
}
func TestMarkdownScrollPreservesPosition(t *testing.T) {
	p := newPointerTest(t, "Chat")
	p.layout = node{Pane: "chat"}
	p.history = []turn{{who: "You", body: "Explain"}}
	p.screen.SetSize(80, 18)
	for i := 0; i < 50; i++ {
		fmt.Fprintf(&p.live, "row%02d **description**\n", i)
	}
	p.paint(p.screen)
	keyboard(p.workspace, tcell.KeyPgUp)
	p.paint(p.screen)
	marker := func() string {
		shown := screenText(p.screen)
		pos := strings.Index(shown, "row")
		if pos == -1 {
			t.Fatal(shown)
		}
		return shown[pos : pos+5]
	}
	before := marker()
	p.live.WriteString(strings.Repeat("next row\n", 8))
	p.paint(p.screen)
	if got := marker(); got != before {
		t.Errorf("streaming shifted first row %s to %s", before, got)
	}
	p.screen.SetSize(40, 14)
	p.paint(p.screen)
	if got := marker(); got != before {
		t.Errorf("resize shifted %s to %s", before, got)
	}
	keyboard(p.workspace, tcell.KeyEscape)
	p.live.WriteString("Final **answer**.")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Final answer.") {
		t.Error("not following latest line")
	}
}

func TestMarkdownModViewport(t *testing.T) {
	for _, cols := range []int{24, 72} {
		screen := composerScreen(t, cols+8, 16)
		p := painter{screen, defaults().palette(), cols + 8, 16}
		screen.Fill('!', tcell.StyleDefault)
		source := "# **Summary**\n\n**Count** &amp; café\n\n<a>plain</a>\n\n```go\n\tvar x = 2\n```\n\n\x1b[31m &#27; &#x202e; &#7;\n\n" + strings.Repeat("界", 50) + "\nEND"
		r := rect{3, 2, cols, 10}
		if start := p.markdown(r, source, 0); start != 0 {
			t.Fatal("first row not visible")
		}
		screen.Show()
		shown := screenText(screen)
		if !strings.Contains(shown, "Summary") || !strings.Contains(shown, "Count & cafe") || strings.Contains(shown, "**") || strings.Contains(shown, "&#") || !strings.Contains(shown, "var x = 2") {
			t.Errorf("missing Mod styling or unsafe text, width %d\n%s", cols, shown)
		}
		if end := p.markdown(r, source, 999); end < 1 {
			t.Fatal("scroll ignored")
		}
		screen.Show()
		if !strings.Contains(screenText(screen), "END") {
			t.Fatal("last row unreachable")
		}
		cells, columns, _ := screen.GetContents()
		for idx, cell := range cells {
			x, y := idx%columns, idx/columns
			if x < r.x || x >= r.x+r.w || y < r.y || y >= r.y+r.h {
				if len(cell.Runes) != 1 || cell.Runes[0] != '!' {
					t.Fatalf("glyph outside pane at %d,%d", x, y)
				}
			}
			if strings.ContainsAny(string(cell.Runes), "\x1b\u202e\a") {
				t.Fatal("control escaped")
			}
		}
	}
}

func TestMarkdownResizeTableAnchor(t *testing.T) {
	p := newPointerTest(t, "Chat")
	p.layout = node{Pane: "chat"}
	var table strings.Builder
	table.WriteString("| Name | File |\n|---|---|\n")
	for i := 0; i < 50; i++ {
		fmt.Fprintf(&table, "| row%02d | src/library/compiler/context/field%02d.go |\n", i, i)
	}
	p.history = []turn{{who: "Codex", body: table.String()}}
	p.screen.SetSize(92, 22)
	p.paint(p.screen)
	keyboard(p.workspace, tcell.KeyPgUp)
	p.paint(p.screen)
	shown := screenText(p.screen)
	offset := strings.Index(shown, "row")
	if offset == -1 {
		t.Fatal(shown)
	}
	before := shown[offset : offset+5]
	p.screen.SetSize(40, 14)
	p.paint(p.screen)
	if shown = screenText(p.screen); !strings.Contains(shown, "Name: "+before) {
		t.Fatal("lost row on narrow table", before, shown)
	}
}

func TestMarkdownPreservesStyledWords(t *testing.T) {
	screen := composerScreen(t, 24, 12)
	p := painter{screen, defaults().palette(), 24, 12}
	p.markdown(rect{0, 0, 24, 12}, "Before the file **compile**.", 0)
	screen.Show()
	if shown := screenText(screen); !strings.Contains(shown, "compile.") {
		t.Fatal(shown)
	}
}

func TestMarkdownBoundedExpansion(t *testing.T) {
	// Repeating a single long definition or table heading may multiply the
	// source size many times. The pane should fall back to literal source.
	label := strings.Repeat("abcdefgh", 512)
	for _, doc := range []string{
		"| " + label + " | B |\n|---|---|\n" + strings.Repeat("| a | b |\n", 80),
		"[link]: https://example.invalid/" + label + "\n\n" + strings.Repeat("[go][link] ", 80),
		strings.Repeat("> ", 80) + "**raw**",
	} {
		rows := renderResponse(doc, 32)
		var shown strings.Builder
		for _, row := range rows {
			for _, s := range row.parts {
				shown.WriteString(s.text)
			}
		}
		if shown.String() != strings.ReplaceAll(doc, "\n", "") {
			t.Errorf("%d source bytes expanded to %d visible bytes", len(doc), shown.Len())
		}
	}
}

func TestMarkdownLiveResponseCache(t *testing.T) {
	s := composerScreen(t, 72, 16)
	p := painter{s, defaults().palette(), 72, 16}
	state := &paneState{}
	r := rect{0, 0, 72, 16}
	count := 0
	summary := func(v string) string { count++; return v }
	history := []turn{{who: "Codex", body: "**Done**"}}
	draw := func(body string) {
		p.transcript(r, state, history, []turn{{who: "Codex", body: body}}, summary)
	}
	draw("# Step")
	draw("# Step")
	if count != 2 {
		t.Fatalf("reparsed the same stream on a status tick %d times", count)
	}
	draw("# Next")
	s.Show()
	if count != 3 || !strings.Contains(screenText(s), "Next") {
		t.Fatal("stream cache stale")
	}
	r.w = 42
	draw("# Next")
	if count != 5 {
		t.Fatal("width did not invalidate both cached turns")
	}
}

func TestMarkdownControlAndPartialDiff(t *testing.T) {
	p := newPointerTest(t, "Chat")
	p.layout = node{Pane: "chat"}
	p.history = []turn{{who: "You", body: "Explain"}}
	p.screen.SetSize(40, 14)
	for _, chunk := range []string{
		"| Term | Notes |\n|---|---|\n| café | **界** |",
		"\n\n<img src='no-fetch'>\x1b]8;;https://bad.invalid\a\u202e\n",
		"\n```diff\n+**raw**\n-\u009d8;\a&#27;\n",
	} {
		before := p.live.String() + chunk
		p.live.WriteString(chunk)
		p.paint(p.screen)
		if p.live.String() != before || p.proposal.kind != "" || p.confirm != nil || p.busy != "" {
			t.Fatal("display changed workflow")
		}
		cells, _, _ := p.screen.GetContents()
		for _, cell := range cells {
			if strings.ContainsAny(string(cell.Runes), "\x1b\x07\u202e\u009d") {
				t.Fatal("control reached TUI")
			}
		}
	}
	if shown := screenText(p.screen); !strings.Contains(shown, "+**raw**") || !strings.Contains(shown, "&#27;") {
		t.Fatal(shown)
	}
}
