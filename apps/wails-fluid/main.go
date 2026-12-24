// Command wails-fluid is the GGUIX reference application drawn with Wails FluidUI.
package main

import (
	"log"
	"os"
	"strings"
	"time"

	"gguix/core"
	"gguix/core/backend"
	"gguix/core/host"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	svc, store, err := backend.Open(appID)
	if err != nil {
		log.Fatal(err)
	}
	benching := core.BenchEnabled()

	notifier := newNotifier()
	options := application.Options{
		Name:        "GGUIX",
		Description: appTitle,
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Linux:       application.LinuxOptions{ProgramName: "gguix-wails-fluid"},
		Services:    notifier.services(),
	}
	wails := application.New(options)
	desk := &desktop{wails: wails, notifier: notifier}
	a := newApp(svc, store, desk, hostInfo(), benching)
	desk.app = a
	desk.buildMenu()
	wails.OnShutdown(a.close)

	desk.window = wails.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: appTitle, Width: a.prefs.WindowWidth, Height: a.prefs.WindowHeight, MinWidth: 1024, MinHeight: 640,
		UseApplicationMenu: true, KeyBindings: desk.keyBindings(),
		Content: window.Content(a.content, window.WithView(func(v *window.View) {
			followTheme(a, wails.Env.IsDarkMode, v)
			v.Layout = func(w, h int) error { desk.saveSize(w, h); return nil }
			a.attach(v.UI)
			// gguix:bench
			if benching {
				go runBench(a)
			}
		})),
	})
	if err := wails.Run(); err != nil {
		log.Fatal(err)
	}
}

// followTheme lets the app force light or dark. A window made by window.Content follows
// the system by itself; in the two fixed modes the palette is put back after each change.
func followTheme(a *App, systemDark func() bool, v *window.View) {
	light, dark := themes()
	forced := false
	v.Update = func() bool {
		switch a.theme {
		case core.ThemeLight:
			v.Theme, forced = light, true
		case core.ThemeDark:
			v.Theme, forced = dark, true
		default:
			if forced { // back to System: ask what the desktop has now
				forced = false
				go func() {
					system := light
					if systemDark() {
						system = dark
					}
					a.post(func() {
						if a.theme == core.ThemeSystem {
							v.Theme = system
						}
					})
				}()
			}
		}
		return false
	}
	v.NextUpdate = func() time.Duration { return -1 } // sleep until something happens
}

// hostInfo is the identity shown in the status bar and the Host panel. Core replaces the
// user and host names when GGUIX_SHOT_IDENTITY is set; the paths would still show them.
func hostInfo() host.Info {
	info := host.Current(appID)
	if home := info.HomeDir; home != "" && os.Getenv("GGUIX_SHOT_IDENTITY") != "" {
		info.HomeDir, info.ConfigDir = "<home>", strings.Replace(info.ConfigDir, home, "<home>", 1)
	}
	return info
}
