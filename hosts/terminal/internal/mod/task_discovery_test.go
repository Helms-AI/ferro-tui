package mod_test

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestOffersTasks(t *testing.T) {
	root := orderedTabs()
	root.Children[2].Children = append(root.Children[2].Children, taskTable([]string{"Review", "Done"}, []string{"Ship", "In progress"}))
	m := tabDraft(t, "Board", root)
	for scope, want := range map[mod.TaskScope]bool{"": true, mod.TasksOpen: true, mod.TasksPending: false, mod.TasksCompleted: true, mod.TasksActive: true, "unknown": false} {
		if m.OffersTasks(scope) != want {
			t.Errorf("scope %q want %t", scope, want)
		}
	}
	pending := tabDraft(t, "Pending", taskTable([]string{"Plan", "To do"}))
	if !pending.OffersTasks(mod.TasksPending) || !pending.OffersTasks(mod.TasksOpen) || pending.OffersTasks(mod.TasksActive) {
		t.Fatal("wrong pending availability")
	}
	for _, view := range mod.TaskCapabilities().Views {
		link := mod.Component{Kind: "navigate", Value: string(view.Destination)}
		only := tabDraft(t, "Starter", mod.Component{Kind: "group", Children: []mod.Component{link}})
		if !only.OffersTasks("") || only.OffersTasks(mod.TasksOpen) || only.OffersTasks(mod.TasksActive) || only.OffersTasks(mod.TasksPending) || only.OffersTasks(mod.TasksCompleted) || only.OffersTasks("unknown") {
			t.Error("wrong link-only availability", view.Destination)
		}
	}
}

func TestOffersTasksGuards(t *testing.T) {
	link := mod.Component{Kind: "navigate", Value: "tasks.local"}
	good := taskTable([]string{"Review", "Done"})
	wrong := good
	wrong.Columns = []string{"Status", "Task"}
	alias := good
	alias.Label = " tasks "
	reject := func(m mod.Manifest) {
		t.Helper()
		for _, scope := range []mod.TaskScope{"", mod.TasksCompleted, "unknown"} {
			if m.OffersTasks(scope) {
				t.Errorf("%s offered %q", m.Title, scope)
			}
		}
	}
	reject(draftForm("Form"))
	reject(tabDraft(t, "Other", mod.Component{Kind: "navigate", Value: "project.files"}))
	reject(tabDraft(t, "Ambiguous", good, link, mod.Component{Kind: "group", Children: []mod.Component{good}}))
	reject(tabDraft(t, "Reversed", link, wrong))
	reject(tabDraft(t, "Noncanonical", alias, link))
	reject(tabDraft(t, "Duplicate", link, taskTable(good.Rows[0], []string{" review ", "To do"})))
	reject(tabDraft(t, "Invalid", link, taskTable(good.Rows[0], []string{"Other", "Unknown"})))
	for _, rows := range [][][]string{nil, {nil}, {{"Review"}}, {{"Review", "Done", "extra"}}, {good.Rows[0], nil}} {
		m := tabDraft(t, "Malformed", link, good)
		m.View[1].Rows = rows
		reject(m)
	}
}
