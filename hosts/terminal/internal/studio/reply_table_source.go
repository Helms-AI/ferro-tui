package studio

import (
	"errors"
	"strings"

	table "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

func replyTableSource(body string) (string, error) {
	if !canParseMarkdown(body) {
		return "", errors.New("Reply too large · Paste one Markdown table instead")
	}
	root := replyParser.Parse(text.NewReader([]byte(body)))
	var found *table.Table
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		if candidate, ok := n.(*table.Table); ok {
			if found != nil {
				return "", errors.New("Multiple tables · Paste just the table you want")
			}
			found = candidate
		}
	}
	missing := errors.New("Choose a reply with one top-level Markdown table")
	if found == nil || found.FirstChild() == nil {
		return "", missing
	}
	// Goldmark pads short rows and discards excess cells. Use the first header
	// cell only as a byte anchor, then take whole lines from the original reply.
	cell := found.FirstChild().FirstChild()
	if cell == nil || cell.Lines().Len() == 0 {
		return "", missing
	}
	offset := cell.Lines().At(0).Start
	start := strings.LastIndexByte(body[:offset], '\n') + 1
	end := start
	// One line for every child (including the header) plus the delimiter.
	for range found.ChildCount() {
		i := strings.IndexByte(body[end:], '\n')
		if i < 0 {
			return "", missing
		}
		end += i + 1
	}
	if i := strings.IndexByte(body[end:], '\n'); i >= 0 {
		return strings.TrimSuffix(body[start:end+i], "\r"), nil
	}
	return body[start:], nil
}
