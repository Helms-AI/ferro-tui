package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"strings"
	"testing"
)

func TestCompactReceiptExplainsReflow(t *testing.T) {
	row := func(parts ...mod.Component) mod.Component {
		return mod.Component{Kind: "group", Value: "horizontal", Children: parts}
	}
	a, b := mod.Component{Kind: "metric", Binding: "run.check"}, mod.Component{Kind: "metric", Binding: "run.test"}
	before := mod.Manifest{SchemaVersion: 2, View: []mod.Component{row(a, b, a, b)}}
	after := mod.Manifest{SchemaVersion: 2, View: []mod.Component{row(a, b), row(a, b)}}
	if got := designSummary(before, after); !strings.Contains(got, "Metric pairs 0 → 2") {
		t.Fatal(got)
	}
	if got := designSummary(after, before); !strings.Contains(got, "Metric pairs 2 → 0") {
		t.Fatal(got)
	}
}

func TestCompactDashboardIntent(t *testing.T) {
	w, m := templatePreviewFixture(t)
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	for _, text := range []string{"Make this more compact", "Make this compact", "Make this dashboard more compact and add tests"} {
		if matched, _ := w.localDashboardEdit(text); matched {
			t.Fatal("intercepted broader request", text)
		}
	}
	if matched, _ := w.localDashboardEdit("Please make this dashboard more compact."); !matched {
		t.Fatal("explicit request not handled locally")
	}
}
