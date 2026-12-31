package studio

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type clipWriter func(string) (string, error)
type replyBlock struct{ label, body string }

const copyMenu = "Copy code block"

func systemClipboard(screen tcell.Screen) clipWriter {
	return func(body string) (string, error) {
		if runtime.GOOS == "darwin" {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, "/usr/bin/pbcopy")
			command.Stdin = strings.NewReader(body)
			return "Copied", command.Run()
		}
		// Terminals can ignore clipboard requests. There is no acknowledgement.
		screen.SetClipboard([]byte(body))
		return "Copy requested · check terminal clipboard support", nil
	}
}

func (w *workspace) latestReply(id string) string {
	history := w.history
	if id != "" {
		side := w.parallel.threads[id]
		if side == nil {
			return ""
		}
		history = side.history
	}
	for i := len(history) - 1; i >= 0; i-- {
		t := history[i]
		if t.who != "You" && !t.incomplete && t.body != "" {
			return t.body
		}
	}
	return ""
}

func codeBlocks(body string) []replyBlock {
	source := []byte(body)
	root := replyParser.Parse(text.NewReader(source))
	var blocks []replyBlock
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		label := "Plain text"
		switch block := n.(type) {
		case *ast.FencedCodeBlock:
			if lang := clean(string(block.Language(source))); lang != "" {
				label = fit(lang, 22)
			}
		case *ast.CodeBlock:
		default:
			return ast.WalkContinue, nil
		}
		if n.Lines().Len() > 0 {
			blocks = append(blocks, replyBlock{label, string(n.Lines().Value(source))})
		}
		return ast.WalkSkipChildren, nil
	})
	return blocks
}

func (w *workspace) copyAnswer(id, arg string) bool {
	body := w.latestReply(id)
	if body == "" {
		w.notice = "No completed reply to copy"
		return false
	}
	if arg == "" {
		return w.copyText(body)
	}
	fields := strings.Fields(arg)
	if len(fields) == 0 || fields[0] != "code" || len(fields) > 2 {
		w.notice = "Use /copy or /copy code 2"
		return false
	}
	if !canParseMarkdown(body) {
		w.notice = "Large reply · use /copy for the full text"
		return false
	}
	blocks := codeBlocks(body)
	if len(blocks) == 0 {
		w.notice = "No code blocks in the last reply"
		return false
	}
	if len(fields) == 2 {
		index, err := strconv.Atoi(fields[1])
		if err != nil || index < 1 || index > len(blocks) {
			w.notice = fmt.Sprintf("Choose from %d blocks", len(blocks))
			return false
		}
		return w.copyText(blocks[index-1].body)
	}
	if len(blocks) == 1 {
		return w.copyText(blocks[0].body)
	}
	w.copyBlocks = blocks
	w.menuAt(copyMenu)
	return true
}

func (w *workspace) copyText(body string) bool {
	if w.clipboard == nil {
		w.notice = "Clipboard unavailable"
		return false
	}
	status, err := w.clipboard(body)
	if err != nil {
		w.notice = "Copy failed · check clipboard access"
		return false
	}
	w.notice = status
	return true
}
