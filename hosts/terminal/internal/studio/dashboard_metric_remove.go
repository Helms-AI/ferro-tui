package studio

import (
	"errors"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// A bare title like "Tests" could mean a button or a group. Require an
// explicit metric label or binding before removing anything locally.
func requestedMetricRemoval(text string) (id mod.MetricID, matched bool, err error) {
	normalized := strings.ToLower(strings.Join(strings.Fields(text), " "))
	target, ok := strings.CutPrefix(strings.TrimPrefix(normalized, "please "), "remove ")
	if !ok {
		return "", false, nil
	}
	target = strings.TrimSuffix(target, ".")
	id, matched = metricOperand(target, false)
	if !matched {
		return "", false, nil
	}
	if id == "" || clean(text) != text {
		return "", true, errors.New("Try “Remove the Tests metric”")
	}
	return id, true, nil
}
