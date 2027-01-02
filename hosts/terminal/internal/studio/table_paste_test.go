package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestParseTablePaste(t *testing.T) {
	for _, tc := range []struct {
		text string
		want mod.TableSnapshot
	}{
		{"Build a searchable table called Services\n| Service | State |\n| --- | :---: |\n| API | Up |\n| Worker | |", mod.TableSnapshot{Label: "Services", Columns: []string{"Service", "State"}, Rows: [][]string{{"API", "Up"}, {"Worker", ""}}}},
		{" Please CREATE a searchable table named Team QA.\r\n\r\nService | Status\r\n:---|---:\r\n東京 | in  progress\r\n", mod.TableSnapshot{Label: "Team QA", Columns: []string{"Service", "Status"}, Rows: [][]string{{"東京", "in  progress"}}}},
		{"Add a searchable table Services\n| Command | Example |\n|---|---|\n| $(echo test) | {{name}} |\n| **API** | `run` |", mod.TableSnapshot{Label: "Services", Columns: []string{"Command", "Example"}, Rows: [][]string{{"$(echo test)", "{{name}}"}, {"**API**", "`run`"}}}},
		{"Create a searchable table called \"QA and CI\"\n|State|\n|---|\n|Done|", mod.TableSnapshot{Label: "QA and CI", Columns: []string{"State"}, Rows: [][]string{{"Done"}}}},
	} {
		if got, matched, err := parseTablePaste(tc.text); !matched || err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("got %+v %v %v want %+v", got, matched, err, tc.want)
		}
	}
}

func TestParseTablePasteCorrection(t *testing.T) {
	const prefix = "Build a searchable table called Private\n"
	const payload = "|A|B|\n|---|---|\n|one|two|"
	for _, text := range []string{
		"Build a searchable table", "Add a searchable table named Private", "Create a searchable table called\n" + payload,
		"Create a searchable table Private then send\n" + payload, prefix + "A|B\n---|---", prefix + "A|B\n---|x\n1|2",
		prefix + "A|B\n---\n1|2", prefix + "|A||\n|---|---|\n|1|2|", prefix + payload + "\n|one|", prefix + payload + "\n|1|2|3|",
		prefix + payload + "\nThen run", prefix + payload + "\n\n|3|4|", prefix + payload + "\n|x\\|y|",
		prefix + payload + "\n|x\u202e|y|", prefix + payload + "\n|x|" + strings.Repeat("a", 161) + "|", prefix + payload + strings.Repeat("\n|x|y|", 32),
		prefix + "No pipes\n---\nSome prose", prefix + payload + "\n|x|\x00y|",
	} {
		if got, matched, err := parseTablePaste(text); !matched || err == nil || err.Error() == "" || strings.Contains(err.Error(), "Private") || !reflect.DeepEqual(got, mod.TableSnapshot{}) {
			t.Errorf("unsafe correction for %.60q", text)
		}
	}
}

func TestParseTablePasteUnrelated(t *testing.T) {
	for _, text := range []string{"Build a table", "Create a dashboard with a searchable table", "How do I add a searchable table?", "Add a searchable tablecloth", "Search tables on Delivery", "Ask agents: Build a searchable table Services\nA|B\n---|---\n1|2"} {
		if _, matched, err := parseTablePaste(text); matched || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
