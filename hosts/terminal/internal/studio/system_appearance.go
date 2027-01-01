package studio

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type preferenceReader func(string, ...string) string

func desktopAppearance(platform string, read preferenceReader) systemAppearance {
	state := systemAppearance{Dark: true}
	switch platform {
	case "darwin":
		const tool = "/usr/bin/defaults"
		state.Dark = read(tool, "read", "-g", "AppleInterfaceStyle") != "Light"
		state.HighContrast = read(tool, "read", "com.apple.universalaccess", "increaseContrast") == "1"
		state.ReducedMotion = read(tool, "read", "com.apple.universalaccess", "reduceMotion") == "1"
	case "linux":
		const tool = "/usr/bin/gsettings"
		const desktop = "org.gnome.desktop.interface"
		state.Dark = read(tool, "get", desktop, "color-scheme") != "'prefer-light'"
		state.HighContrast = read(tool, "get", "org.gnome.desktop.a11y.interface", "high-contrast") == "true"
		state.ReducedMotion = read(tool, "get", desktop, "enable-animations") == "false"
	}
	return state
}

func systemPreferences(parent context.Context) systemAppearance {
	if runtime.GOOS == "linux" && os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return systemAppearance{Dark: true}
	}
	ctx, cancel := context.WithTimeout(parent, 500*time.Millisecond)
	defer cancel()
	return desktopAppearance(runtime.GOOS, func(cmd string, args ...string) string {
		out, err := exec.CommandContext(ctx, cmd, args...).Output()
		if err != nil {
			// macOS removes the style key when switching back to Light.
			if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 1 && args[len(args)-1] == "AppleInterfaceStyle" {
				return "Light"
			}
			return ""
		}
		return strings.TrimSpace(string(out))
	})
}

// Keep preference subprocesses off the input loop. Only the loop touches
// the engine, projection cache and screen.
func observeAppearance(ctx context.Context, initial systemAppearance) <-chan systemAppearance {
	changes := make(chan systemAppearance)
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		previous := initial
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				state := systemPreferences(ctx)
				if state != previous {
					select {
					case changes <- state:
						previous = state
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()
	return changes
}
