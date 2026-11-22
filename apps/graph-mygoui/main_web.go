//go:build js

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
		win := mygo.NewWindow(mygo.WindowOptions{Title: "GGUIX Graph - MyGo", Content: ui.View(a.view)})
		a.post = win.Update
		a.wake = win.Invalidate
		a.loadGraph()
		if a.bench {
			go runBench(a, func() {})
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
