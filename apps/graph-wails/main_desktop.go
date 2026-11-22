//go:build !server

package main

// Desktop target: the window and its saved size.

import (
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type desktopPlatform struct{ app *application.App }

func (p *desktopPlatform) Target() string { return "desktop" }
func (p *desktopPlatform) Quit()          { p.app.Quit() }

func assetMiddleware() application.Middleware { return nil }

func configureTarget(*application.Options) {}

func setupTarget(app *application.App, svc *GraphService) {
	svc.plat = &desktopPlatform{app: app}
	p := svc.prefs.Load()
	w, h := p.WindowWidth, p.WindowHeight
	if w < 1024 || svc.bench {
		w = 1280
	}
	if h < 640 || svc.bench {
		h = 800
	}
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: appTitle, Width: w, Height: h, MinWidth: 1024, MinHeight: 640, URL: "/",
	})
	var timer *time.Timer
	var mu sync.Mutex
	win.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
		mu.Lock()
		defer mu.Unlock()
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(400*time.Millisecond, func() {
			cw, ch := win.Size()
			svc.noteWindowSize(cw, ch)
		})
	})
}
