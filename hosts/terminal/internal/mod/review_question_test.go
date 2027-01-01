package mod

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReviewQuestionJSON(t *testing.T) {
	form, err := TextWorkflow("Daily", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	encode := func(m Manifest, question string) string {
		t.Helper()
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "review_question") {
			t.Fatal("unset review question must be omitted")
		}
		q, err := json.Marshal(question)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw[:len(raw)-1]) + `,"review_question":` + string(q) + "}"
	}
	for _, question := range []string{"What should we review?", "Contact dev@example.org?", strings.Repeat("é", 120)} {
		m, err := parseManifest(encode(form, question))
		if err != nil {
			t.Error("valid review question rejected", err)
			continue
		}
		data, err := json.Marshal(m)
		var wire struct {
			Question string `json:"review_question"`
		}
		if err != nil || json.Unmarshal(data, &wire) != nil || wire.Question != question {
			t.Error("question changed during round trip")
		}
	}
	for _, question := range []string{strings.Repeat("é", 120) + "x", "  ", " leading", "@source.ferro", "Read @source.ferro", "Read\u00a0@source.ferro", "trailing\u00a0", "{owner}", "open{", "close}", "a\tb", "a\nb", "a\rb", "a\x00b", "a\u2028b", "a\u2029b", "a\u202eb"} {
		if _, err := parseManifest(encode(form, question)); err == nil {
			t.Errorf("accepted invalid question %q", question)
		}
	}
	dashboard, err := Dashboard("Desk", []Component{{Kind: "metric", Binding: "git.branch"}})
	if err != nil {
		t.Fatal(err)
	}
	action := form
	action.Commands = []Command{{ID: "build", Label: "Build", Action: "build"}}
	mixed := form
	mixed.Commands = append([]Command{form.Commands[0]}, action.Commands...)
	for _, m := range []Manifest{dashboard, action, mixed} {
		if err := Validate(m); err != nil {
			t.Fatal("invalid control", err)
		}
		if _, err := parseManifest(encode(m, "What needs review?")); err == nil {
			t.Error("accepted question outside a render-only form")
		}
	}
}

func TestReviewQuestionCapabilityJSON(t *testing.T) {
	data, err := json.Marshal(FormCapabilities())
	var wire struct {
		Max int `json:"max_review_question_bytes"`
	}
	if err != nil || json.Unmarshal(data, &wire) != nil || wire.Max != 240 {
		t.Fatal("missing review question byte limit", string(data))
	}
}
