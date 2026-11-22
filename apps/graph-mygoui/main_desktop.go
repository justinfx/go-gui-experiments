//go:build !js

package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"gguix/core"
	"gguix/core/backend"
	"gguix/core/graph"
	"gguix/core/prefs"
)

func main() {
	svc, err := backend.OpenGraph()
	if err != nil {
		log.Fatal(err)
	}
	if core.BenchEnabled() && backend.Mode == "memory" {
		svc = graph.NewMemory(graph.Options{Latency: 50 * time.Millisecond, Seed: 1})
	}
	a := newApp(svc, prefs.Default(appID), core.BenchEnabled())
	mygo.App.WhenReady(func() {
		w, h := a.prefs.WindowWidth, a.prefs.WindowHeight
		if w < 1024 || a.bench {
			w = 1280
		}
		if h < 640 || a.bench {
			h = 800
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "GGUIX Graph - MyGo",
			Width:     w,
			Height:    h,
			MinWidth:  1024,
			MinHeight: 640,
			Content:   ui.View(a.view),
		})
		a.post = win.Update
		a.wake = win.Invalidate
		win.OnResize(func() { a.setWindowSize(win.Size()) })
		a.loadGraph()
		if a.bench {
			go runBench(a, func() { mygo.App.Quit() })
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
