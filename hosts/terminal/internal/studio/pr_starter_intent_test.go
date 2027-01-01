package studio

import (
	"strings"
	"testing"
)

func TestPullRequestReviewStarter(t *testing.T) {
	for _, text := range []string{
		"Build me a pull request review workflow", "Create a PR review form", "Build a Mod that helps me review pull requests",
		"Please design a new pull request review form.", "CREATE A PR REVIEW WORKFLOW",
	} {
		if title, ok := starterFormRequest(text); !ok || title != "Pull request review" {
			t.Errorf("%q returned %q, %v", text, title, ok)
		}
		for _, suffix := range []string{" and run tests", " for this website", " in src/main.go", "\nMerge the PR"} {
			if _, ok := starterFormRequest(text + suffix); ok {
				t.Errorf("partially matched %q", text+suffix)
			}
		}
	}
	for _, text := range []string{"Review pull requests", "Create a PR", "Build a Mod that reviews pull requests automatically", "How do I create a PR review form?", "Create a PR review script"} {
		if _, ok := starterFormRequest(text); ok {
			t.Errorf("claimed %q", text)
		}
	}
}

func TestNamedPullRequestReviewStarter(t *testing.T) {
	for _, text := range []string{
		"Build me a pull request review workflow called Release Gate",
		"Create a PR review form named Release Gate",
		"Build a Mod that helps me review pull requests called Release Gate",
	} {
		if _, ok := starterFormRequest(text); ok {
			t.Errorf("dropped custom title from %q", text)
		}
		match := namedStarterPhrase.FindStringSubmatch(text)
		if match == nil || starterTitle(match[1]) != "Pull request review" || strings.TrimSpace(match[2]) != "Release Gate" {
			t.Errorf("missing named review starter for %q", text)
		}
	}
}
