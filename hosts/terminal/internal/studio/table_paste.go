package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var (
	tablePasteStart   = regexp.MustCompile(`(?i)^(?:please\s+)?(?:build|create|add)\s+a\s+searchable\s+table\b`)
	tablePasteTitle   = regexp.MustCompile(`^ +(?:(?i:called|named) +)?` + sectionTitlePattern + `[.:]?$`)
	tablePasteDivider = regexp.MustCompile(`^:?-{3,}:?$`)
	errTablePaste     = errors.New("Start with “Build a searchable table called Services”, then paste a Markdown table with a header, divider and data")
	errTableRows      = errors.New("Use matching pipe columns on every line, --- under each heading and no escaped pipes")
)

func parseTablePaste(text string) (table mod.TableSnapshot, matched bool, err error) {
	text = strings.TrimSpace(text)
	prefix := tablePasteStart.FindString(text)
	if prefix == "" {
		return table, false, nil
	}
	header, body, ok := strings.Cut(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if !ok || len(header) < len(prefix) || clean(header) != header {
		return table, true, errTablePaste
	}
	match := tablePasteTitle.FindStringSubmatch(strings.TrimRight(header[len(prefix):], " "))
	if match == nil || strings.EqualFold(match[1], "called") || strings.EqualFold(match[1], "named") {
		return table, true, errTablePaste
	}
	label, ok := sectionTitle(match[1])
	if !ok {
		return table, true, errTablePaste
	}
	return parseTableBody(label, body)
}

func parseTableBody(label, body string) (table mod.TableSnapshot, matched bool, err error) {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.SplitN(strings.Trim(body, " \n"), "\n", 35)
	if len(lines) < 3 {
		return table, true, errTablePaste
	}
	if len(lines) > 34 {
		return table, true, errors.New("Use up to 32 data rows")
	}
	result := mod.TableSnapshot{Label: label}
	for i, line := range lines {
		cells := tablePasteCells(line)
		if len(cells) == 0 || i > 0 && len(cells) != len(result.Columns) {
			return table, true, errTableRows
		}
		switch i {
		case 0:
			result.Columns = cells
		case 1:
			for _, cell := range cells {
				if !tablePasteDivider.MatchString(cell) {
					return table, true, errTableRows
				}
			}
		default:
			result.Rows = append(result.Rows, cells)
		}
	}
	if _, err := mod.SearchableTable(result); err != nil {
		return table, true, err
	}
	return result, true, nil
}

// Split only Markdown's structural pipes and padding. Inline markup and
// expressions are literal data and must never pass through a renderer.
func tablePasteCells(line string) []string {
	if !strings.Contains(line, "|") || strings.Contains(line, `\|`) || clean(line) != line {
		return nil
	}
	line = strings.TrimSpace(line)
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	cells := strings.SplitN(line, "|", 9)
	for i := range cells {
		cells[i] = strings.Trim(cells[i], " ")
	}
	return cells
}
