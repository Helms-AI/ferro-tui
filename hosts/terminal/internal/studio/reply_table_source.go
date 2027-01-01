package studio

import (
	"errors"
	"strings"

	table "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

var errMissingReplyTable = errors.New("Choose a reply with a top-level Markdown table")

func replyTableSource(body string) (string, error) {
	sources, err := replyTableSources(body)
	if err != nil {
		return "", err
	}
	if len(sources) != 1 {
		return "", errors.New("Multiple tables · Paste just the table you want")
	}
	return sources[0], nil
}

func replyTableSources(body string) ([]string, error) {
	if !canParseMarkdown(body) {
		return nil, errors.New("Reply too large · Paste one Markdown table instead")
	}
	root := replyParser.Parse(text.NewReader([]byte(body)))
	var sources []string
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		candidate, ok := n.(*table.Table)
		if !ok {
			continue
		}
		if len(sources) == 32 {
			return nil, errors.New("Choose a reply with up to 32 tables")
		}
		source, err := rawReplyTable(body, candidate)
		if err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}
	if len(sources) == 0 {
		return nil, errMissingReplyTable
	}
	return sources, nil
}

func rawReplyTable(body string, found *table.Table) (string, error) {
	if found.FirstChild() == nil {
		return "", errMissingReplyTable
	}
	// Goldmark pads short rows and discards excess cells. Use the first header
	// cell only as a byte anchor, then take whole lines from the original reply.
	cell := found.FirstChild().FirstChild()
	if cell == nil || cell.Lines().Len() == 0 {
		return "", errMissingReplyTable
	}
	offset := cell.Lines().At(0).Start
	start := strings.LastIndexByte(body[:offset], '\n') + 1
	end := start
	// One line for every child (including the header) plus the delimiter.
	for range found.ChildCount() {
		i := strings.IndexByte(body[end:], '\n')
		if i < 0 {
			return "", errMissingReplyTable
		}
		end += i + 1
	}
	if i := strings.IndexByte(body[end:], '\n'); i >= 0 {
		return strings.TrimSuffix(body[start:end+i], "\r"), nil
	}
	return body[start:], nil
}
