package agent

import (
	"regexp"
	"strconv"
	"strings"
)

// ollama show starts with a small Model table. Discard everything beyond
// the prefix, including potentially large templates and license bodies.
type localModelTable []byte

func (table *localModelTable) Write(data []byte) (int, error) {
	const limit = 4096
	*table = append(*table, data[:min(len(data), limit-len(*table))]...)
	return len(data), nil
}

var parameterCount = regexp.MustCompile(`^[0-9]{1,12}([.][0-9]{1,4})?[KMGBT]?$`)

func (table localModelTable) describe(d *Details) {
	header, rows, ok := strings.Cut(strings.TrimSpace(string(table)), "\n")
	if !ok || strings.TrimSpace(header) != "Model" {
		return
	}
	for row := range strings.SplitSeq(rows, "\n") {
		fields := strings.Fields(row)
		if len(fields) < 2 {
			break
		}
		key := strings.Join(fields[:len(fields)-1], " ")
		value := fields[len(fields)-1]
		switch key {
		case "context length", "embedding length":
			n, err := strconv.ParseInt(value, 10, 64)
			if err == nil && n > 0 {
				if key == "context length" {
					d.ContextLimit = &n
				} else {
					d.EmbeddingLength = &n
				}
			}
		case "architecture":
			if reportable(reportedLabel, value) {
				d.Architecture = value
			}
		case "parameters":
			if parameterCount.MatchString(value) {
				d.Parameters = value
			}
		case "quantization":
			if reportable(reportedLabel, value) {
				d.Quantization = value
			}
		}
	}
}
