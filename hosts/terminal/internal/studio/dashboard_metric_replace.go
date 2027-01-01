package studio

import (
	"errors"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Match the source first. A destination called "Tests" does not make an
// instruction to replace a title or a button a local metric edit.
func requestedMetricReplacement(text string) (from, to mod.MetricID, matched bool, err error) {
	normalized := strings.ToLower(strings.Join(strings.Fields(text), " "))
	args, ok := strings.CutPrefix(strings.TrimPrefix(normalized, "please "), "replace ")
	if !ok {
		return "", "", false, nil
	}
	source, target, _ := strings.Cut(strings.TrimSuffix(args, ".")+" ", " with ")
	from, matched = metricOperand(strings.TrimSpace(source), true)
	if !matched {
		return "", "", false, nil
	}
	to, _ = metricOperand(strings.TrimSpace(target), true)
	if from == "" || to == "" || clean(text) != text {
		return "", "", true, errors.New("Try “Replace Tests with Tools”")
	}
	return from, to, true, nil
}

// A metric marker or a catalog namespace also identifies an incomplete
// request. Return an empty ID in that case so the user can correct it.
func metricOperand(label string, allowBareTitle bool) (mod.MetricID, bool) {
	label = strings.TrimPrefix(label, "the ")
	name, hasMarker := strings.CutSuffix(label, " metric")
	explicit := strings.HasSuffix(strings.TrimRight(label, "?!,;:."), " metric")
	for _, id := range mod.DashboardCapabilities().Bindings {
		metric, _ := mod.LookupMetric(mod.MetricID(id))
		titleMatches := strings.EqualFold(name, metric.Title) || strings.EqualFold(name, metric.Discovery)
		if name == id || (hasMarker || allowBareTitle) && titleMatches {
			return metric.ID, true
		}
		namespace, _, ok := strings.Cut(id, ".")
		if ok && strings.HasPrefix(name, namespace+".") {
			explicit = true
		}
	}
	return "", explicit || name == "metric" || strings.Contains(name, " metric ") || (allowBareTitle && strings.HasPrefix(name, "metric "))
}
