// Package studio binds the Ferro workspace contract to a terminal event loop.
package studio

import (
	"context"
	"fmt"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/identity"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"
)

// Version names this exact build. A preview includes its branch and commit.
func Version() string { return identity.Version }
func Catalog() []runner.Command {
	out := slices.Clone(spec.Actions)
	for i := range out {
		out[i].Args = slices.Clone(out[i].Args)
	}
	return out
}
func Run(dir, configDir, binDir string, extra []runner.Command) error {
	p, e := loadSettings(configDir)
	if e != nil {
		return fmt.Errorf("open settings in %s: %w", configDir, e)
	}
	runtime, err := openThemeRuntime()
	if err != nil {
		return fmt.Errorf("load Ferro theme engine: %w", err)
	}
	defer runtime.close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine := themeEngine{resolve: runtime.resolve, system: systemPreferences(ctx)}
	appearanceChanges := observeAppearance(ctx, engine.system)
	w := newWorkspaceWithCatalog(dir, configDir, binDir, p, extra, engine.sources())
	s, e := tcell.NewScreen()
	if e != nil {
		return e
	}
	if e = s.Init(); e != nil {
		return e
	}
	defer s.Fini()
	w.clipboard = systemClipboard(s)
	defer w.parallel.stop()
	defer w.mods.stop()
	defer w.mods.builder.stop()
	defer func() { w.mods.wizard.design.stop() }()
	w.beginModScan("", false)
	modTick := time.NewTicker(time.Second)
	defer modTick.Stop()
	s.EnableMouse(tcell.MouseDragEvents)
	s.EnableFocus()
	s.EnablePaste()
	events := make(chan tcell.Event, 32)
	stop := make(chan struct{})
	defer close(stop)
	go s.ChannelEvents(events, stop)
	tick := time.NewTicker(120 * time.Millisecond)
	defer tick.Stop()
	dashboardTick := time.NewTicker(30 * time.Second)
	defer dashboardTick.Stop()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	defer func() {
		if w.cancel != nil {
			w.cancel()
		}
	}()
	for !w.quit {
		if !w.pasting {
			w.paint(s)
		}
		var progress <-chan time.Time
		if w.busy != "" {
			progress = tick.C
		} else if w.hasDashboard() {
			progress = dashboardTick.C
		}
		select {
		case state := <-appearanceChanges:
			engine.system = state
			w.refreshAppearance()
		case <-modTick.C:
			w.refreshAppearance()
			w.beginModScan("", false)
		case e := <-w.mods.events:
			w.receiveMods(e)
		case partial := <-w.mods.builder.progress:
			w.previewDashboard(partial)
		case reply := <-w.mods.builder.replies:
			w.receiveBuilder(reply)
		case reply := <-w.mods.wizard.design.replies:
			w.receiveModDesign(reply)
		case <-signals:
			return nil
		case <-progress:
		case e := <-w.parallel.events:
			w.parallel.receive(e)
			for len(w.parallel.events) > 0 {
				w.parallel.receive(<-w.parallel.events)
			}
		case u := <-w.updates:
			w.receive(u)
			for len(w.updates) > 0 {
				w.receive(<-w.updates)
			}
		case evt, ok := <-events:
			if !ok {
				return nil
			}
			switch k := evt.(type) {
			case *tcell.EventResize:
				w.pointer.cancel()
				s.Sync()
			case *tcell.EventFocus:
				if !k.Focused {
					w.pointer.cancel()
					w.pointer.down = false
				}
			case *tcell.EventKey:
				w.key(k)
			case *tcell.EventPaste:
				w.pasteTarget = nil
				w.pasting = k.Start()
			case *tcell.EventMouse:
				w.mouse(s, k)
			case *tcell.EventError:
				return k
			}
		}
	}
	return nil
}
