package studio

import (
	"strings"
	"testing"
)

func TestSystemAppearanceSignals(t *testing.T) {
	for _, platform := range []string{"darwin", "linux"} {
		t.Run(platform, func(t *testing.T) {
			read := func(cmd string, args ...string) string {
				if !strings.HasPrefix(cmd, "/usr/bin/") {
					t.Fatalf("unexpected tool %q", cmd)
				}
				switch args[len(args)-1] {
				case "AppleInterfaceStyle":
					return "Light"
				case "color-scheme":
					return "'prefer-light'"
				case "increaseContrast", "reduceMotion":
					return "1"
				case "high-contrast":
					return "true"
				case "enable-animations":
					return "false"
				}
				return ""
			}
			if got := desktopAppearance(platform, read); got != (systemAppearance{HighContrast: true, ReducedMotion: true}) {
				t.Fatalf("system appearance: %+v", got)
			}
			if got := desktopAppearance(platform, func(string, ...string) string { return "" }); got != (systemAppearance{Dark: true}) {
				t.Fatalf("missing settings: %+v", got)
			}
		})
	}
}
