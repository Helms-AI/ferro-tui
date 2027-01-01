package studio

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	table "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var replyParser = goldmark.New(goldmark.WithExtensions(extension.Table)).Parser()

type markdownDocument struct {
	textFlow
	source []byte
	extra  int
}

// Reference links and stacked table labels can repeat the same large string.
// Give them a shared expansion budget, then present the source literally.
func (d *markdownDocument) reserve(bytes int) bool {
	d.extra += bytes
	return d.extra <= 256<<10
}

func renderResponse(body string, cols int) []formattedRow {
	doc := markdownDocument{textFlow: textFlow{cols: max(2, cols)}}
	if !canParseMarkdown(body) {
		doc.plain(body)
		return doc.rows
	}
	doc.source = []byte(body)
	root := replyParser.Parse(text.NewReader(doc.source))
	doc.blocks(root, "", "")
	if !doc.reserve(0) {
		doc.rows, doc.line = nil, 0
		doc.plain(body)
	}
	return doc.rows
}

func canParseMarkdown(body string) bool {
	// Limit parsing work for machine-sized responses. In particular GFM tables
	// can expand a wide header and many short rows into a huge rectangular AST.
	if len(body) > 128<<10 || strings.Count(body, "\n") > 4096 || strings.Count(body, "|") > 4096 {
		return false
	}
	for row := range strings.SplitSeq(body, "\n") {
		if strings.Count(row, "|") > 64 || strings.Count(row, ">") > 64 ||
			strings.Count(row, "- ")+strings.Count(row, "+ ")+strings.Count(row, "* ") > 64 {
			return false
		}
	}
	return true
}

func proseText(raw []byte) string {
	decoded := util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(raw)))
	return clean(string(decoded))
}

// Parse inline nodes into inert, sanitized spans. Neither terminal escape
// sequences nor HTML, remote images, or link actions reach the terminal.
func (d *markdownDocument) inline(parent ast.Node, format ink) spans {
	var parts spans
	var visit func(ast.Node, ink)
	visit = func(node ast.Node, style ink) {
		add := func(s string, role ink) { parts = append(parts, span{s, role}) }
		switch n := node.(type) {
		case *ast.Text:
			raw := n.Value(d.source)
			if style&literal != 0 || n.IsRaw() {
				add(clean(string(raw)), style)
			} else {
				add(proseText(raw), style)
			}
			if n.SoftLineBreak() || n.HardLineBreak() {
				if style&literal != 0 {
					add(" ", style)
				} else {
					add("\n", style)
				}
			}
			return
		case *ast.String:
			add(clean(string(n.Value)), style)
			return
		case *ast.RawHTML:
			add(clean(string(n.Segments.Value(d.source))), literal)
			return
		case *ast.AutoLink:
			add(proseText(n.URL(d.source)), style|link)
			return
		case *ast.Emphasis:
			if n.Level == 1 {
				style |= emphasis
			} else {
				style |= strong
			}
		case *ast.CodeSpan:
			style |= literal
		case *ast.Link:
			style |= link
		case *ast.Image:
			add("Image · ", muted)
		}
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			visit(child, style)
		}
		switch n := node.(type) {
		case *ast.Link:
			if d.reserve(len(n.Destination)) {
				add(" ("+proseText(n.Destination)+")", muted)
			}
		case *ast.Image:
			if d.reserve(len(n.Destination)) {
				add(" ("+proseText(n.Destination)+")", muted)
			}
		}
	}
	visit(parent, format)
	return parts
}

func (d *markdownDocument) paragraph(n ast.Node, first, indent string, format ink) {
	parts := d.inline(n, format)
	if parent, ok := n.Parent().(*ast.ListItem); ok && parent.FirstChild() == n {
		if marker, ok := checklistMarker(parent, d.source); ok {
			parts = checklistText(parts)
			if marker == "✓ " {
				for i := range parts {
					parts[i].ink |= muted
				}
			}
		}
	}
	start := 0
	for i, part := range parts {
		if part.text == "\n" {
			d.write(first, indent, parts[start:i])
			first = indent
			start = i + 1
		}
	}
	if start < len(parts) {
		d.write(first, indent, parts[start:])
	}
}

func (d *markdownDocument) code(n ast.Node, first, indent, lang string) {
	if lang != "" {
		d.write(first, indent, spans{{lang, muted | strong}})
		first = indent
	}
	for i := 0; i < n.Lines().Len(); i++ {
		seg := n.Lines().At(i)
		s := clean(strings.ReplaceAll(strings.TrimRight(string(seg.Value(d.source)), "\r\n"), "\t", "    "))
		role := literal
		if lang == "diff" {
			switch {
			case strings.HasPrefix(s, "+"):
				role |= added
			case strings.HasPrefix(s, "-"):
				role |= removed
			case strings.HasPrefix(s, "@@"):
				role |= muted
			}
		}
		d.write(first, indent, spans{{s, role}})
		first = indent
	}
}

func (d *markdownDocument) blocks(parent ast.Node, first, indent string) {
	for block := parent.FirstChild(); block != nil; block = block.NextSibling() {
		if block.PreviousSibling() != nil && block.HasBlankPreviousLines() {
			d.blank()
		}
		switch n := block.(type) {
		case *ast.Heading:
			d.paragraph(n, first, indent, heading)
		case *ast.Paragraph, *ast.TextBlock:
			d.paragraph(n, first, indent, 0)
		case *ast.ThematicBreak:
			d.write(first, indent, spans{{strings.Repeat("─", max(2, d.cols-width(indent))), muted}})
		case *ast.FencedCodeBlock:
			d.code(n, first, indent, clean(string(n.Language(d.source))))
		case *ast.CodeBlock:
			d.code(n, first, indent, "")
		case *ast.HTMLBlock:
			html := n.Lines().Value(d.source)
			if n.HasClosure() {
				html = append(html, n.ClosureLine.Value(d.source)...)
			}
			for row := range bytes.SplitSeq(bytes.TrimSuffix(html, []byte("\n")), []byte("\n")) {
				d.write(first, indent, spans{{clean(string(row)), literal}})
				first = indent
			}
		case *ast.Blockquote:
			d.blocks(n, first+"│ ", indent+"│ ")
		case *ast.List:
			count := n.Start
			for child := n.FirstChild(); child != nil; child = child.NextSibling() {
				if child.PreviousSibling() != nil && child.HasBlankPreviousLines() {
					d.blank()
				}
				marker := "• "
				if n.IsOrdered() {
					marker = strconv.Itoa(count) + ". "
					count++
				}
				if status, ok := checklistMarker(child, d.source); ok {
					if n.IsOrdered() {
						marker += status
					} else {
						marker = status
					}
				}
				d.blocks(child, first+marker, indent+strings.Repeat(" ", width(marker)))
				first = indent
			}
		case *table.Table:
			d.table(n, first, indent)
		}
		first = indent
	}
}

// A literal checkbox may span several text nodes. Consume its four ASCII
// bytes before wrapping while keeping the remaining inline styles intact.
func checklistText(parts spans) spans {
	remaining := 4
	for len(parts) > 0 && remaining > 0 {
		n := min(remaining, len(parts[0].text))
		parts[0].text = parts[0].text[n:]
		remaining -= n
		if parts[0].text == "" {
			parts = parts[1:]
		}
	}
	return parts
}
