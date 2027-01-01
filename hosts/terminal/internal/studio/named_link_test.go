package studio

import (
	"os"
	"testing"
)

func TestResolveSavedLink(t *testing.T) {
	w, _ := workflowLookupFixture(t)
	board, _ := offlineRevisionFixture(t, "chat")
	for _, tc := range []struct {
		host        *workspace
		input, want string
	}{
		{w, "Add a link to saved workflow Weekly Review", "Add a link to workflow brief"},
		{w, "Please Remove the link to the saved workflow weekly REVIEW.", "Remove a link to workflow brief"},
		{w, "Add the link to the saved workflow Weekly Review to tab Checks", "Add a link to workflow brief to tab Checks"},
		{w, "Add link to saved workflow brief to this tab", "Add a link to workflow brief to this tab"},
		{board, "Add a link to saved dashboard Quality", "Add a link to dashboard quality"},
		{board, "Remove a link to the saved dashboard quality", "Remove a link to dashboard quality"},
	} {
		got, err := tc.host.resolveSavedLink(tc.input)
		if err != nil || got != tc.want {
			t.Errorf("%q got %q %v, want %q", tc.input, got, err, tc.want)
		}
	}
	for _, text := range []string{"Add a link to Saved workflows", "Add a link to the Saved dashboards", "Add a link to workflow lost", "remove the link to dashboard uninstalled.", "Add a link to my Status form", "Explain a link to a saved workflow", "Add saved dashboard Quality as a tab"} {
		if got, err := w.resolveSavedLink(text); got != text || err != nil {
			t.Errorf("intercepted %q", text)
		}
	}
}

func TestResolveSavedLinkGuards(t *testing.T) {
	w, e := workflowLookupFixture(t)
	const valid = "Add a link to saved workflow Weekly Review"
	for _, input := range []string{"Add a link to saved workflow", "Add a link to the saved dashboard", "Add a link to saved dashboard brief", "Add a link to saved workflow missing", "Remove a link to saved workflow Weekly Review to this tab", valid + " and build", valid + " to tab", valid + " to this tab Checks", valid + " to tab Checks and run", valid + "\n", valid + " to tab A to tab B"} {
		if got, err := w.resolveSavedLink(input); got != "" || err == nil {
			t.Errorf("expected correction for %q, got %q", input, got)
		}
	}
	if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := w.resolveSavedLink(valid); got != "" || err == nil {
		t.Fatal("accepted stale source")
	}
}
