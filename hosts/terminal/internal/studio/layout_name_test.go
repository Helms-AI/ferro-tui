package studio

import (
	"strings"
	"testing"
)

func TestLayoutNamesInSettings(t *testing.T) {
	for _, tc := range []struct {
		name  string
		valid bool
	}{
		{"Engineering environment", true},
		{"9 A.B C_-.", true},
		{"1", true},
		{"A..._.-", true},
		{"A " + strings.Repeat("z", 38), true},
		{"A " + strings.Repeat("z", 39), false},
		{"", false},
		{" Engineering", false},
		{"Engineering ", false},
		{"Engineering  environment", false},
		{"Engineering\tenvironment", false},
		{"Engineering\n", false},
		{"Données", false},
		{"_Team", false},
		{".Team", false},
		{"-Team", false},
		{"Dev/test", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			p := defaults()
			p.Layouts[tc.name] = preset("Chat")
			p.Start = tc.name
			if err := p.save(dir); err != nil {
				t.Fatal(err)
			}
			got, err := loadSettings(dir)
			if (err == nil) != tc.valid || tc.valid && got.Start != tc.name {
				t.Fatalf("layout %q: start %q, error %v", tc.name, got.Start, err)
			}
		})
	}
	if identifier.MatchString("Engineering environment") {
		t.Fatal("saved Chat identifiers must remain space-free")
	}
}
