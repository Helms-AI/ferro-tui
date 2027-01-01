package studio

import "github.com/yuin/goldmark/ast"

// Require literal leading text. A resolved shortcut reference can have the
// same source prefix as a completed task, but starts with an inline link.
func checklistMarker(item ast.Node, source []byte) (string, bool) {
	if item == nil || item.Kind() != ast.KindListItem {
		return "", false
	}
	block := item.FirstChild()
	if block == nil || (block.Kind() != ast.KindParagraph && block.Kind() != ast.KindTextBlock) || block.Lines().Len() == 0 {
		return "", false
	}
	first, ok := block.FirstChild().(*ast.Text)
	if !ok {
		return "", false
	}
	line := block.Lines().At(0)
	if first.Segment.Start != line.Start || line.Start < 0 || line.Stop > len(source) || line.Stop-line.Start < 4 {
		return "", false
	}
	switch string(source[line.Start : line.Start+4]) {
	case "[ ] ":
		return "☐ ", true
	case "[x] ", "[X] ":
		return "✓ ", true
	}
	return "", false
}
