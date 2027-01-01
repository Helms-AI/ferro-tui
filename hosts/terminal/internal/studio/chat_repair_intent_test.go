package studio

import (
	"strings"
	"testing"
)

func TestRepairModIntent(t *testing.T) {
	for input, want := range map[string]string{
		"Repair Mod Greeting":                   "Greeting",
		"  please REPAIR mod Team Greeting.  ":  "Team Greeting",
		"Repair Mod nightly-qa_2":               "nightly-qa_2",
		"Repair Mod Déploiement 3":              "Déploiement 3",
		"Repair Mod build-and-test":             "build-and-test",
		"Repair Mod " + strings.Repeat("A", 80): strings.Repeat("A", 80),
	} {
		if got, matched, err := parseRepairMod(input); got != want || !matched || err != nil {
			t.Errorf("%q got %q matched=%t err=%v", input, got, matched, err)
		}
	}
}

func TestRepairModCorrection(t *testing.T) {
	for _, input := range []string{
		"Repair Mod", "Please repair Mod.", "Repair Mod: Private", "Repair Mod : Private",
		"Repair Mod Private then run tests", "Repair Mod Private AND restart", "Repair Mod Private; run", "Repair Mod Private && deploy",
		"Repair Mod Private\nrun", "Repair Mod Private/secret", "Repair Mod ---", "Repair Mod " + strings.Repeat("é", 41), "Repair Mod " + strings.Repeat("x", 81),
	} {
		if name, matched, err := parseRepairMod(input); name != "" || !matched || err == nil || !strings.Contains(err.Error(), "Repair Mod") || strings.Contains(err.Error(), "Private") {
			t.Errorf("expected local correction for %q; got %q %t %v", input, name, matched, err)
		}
	}
}

func TestRepairModProse(t *testing.T) {
	for _, input := range []string{"repair module", "Repair modules in the app", "How do I repair Mod Greeting?", "Repair Mod.go", "Repair ModLoader", "Repair the Mod system", "/mod repair Greeting"} {
		if name, matched, err := parseRepairMod(input); name != "" || matched || err != nil {
			t.Errorf("claimed unrelated request %q", input)
		}
	}
}
