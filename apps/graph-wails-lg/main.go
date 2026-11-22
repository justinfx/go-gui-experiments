package main

import (
	"embed"
	"log"
	"time"

	"gguix/core"
	"gguix/core/backend"
	"gguix/core/graph"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails embeds the built frontend into the binary.
//
//go:embed all:frontend/dist
var assets embed.FS

const appTitle = "GGUIX Graph - Wails LiteGraph"

func main() {
	bench := core.BenchEnabled()
	var gs graph.Service
	if bench {
		// Bench mode: always 50 ms latency, whatever the environment says.
		gs = graph.NewMemory(graph.Options{Latency: 50 * time.Millisecond, Seed: 1})
	} else {
		var err error
		if gs, err = backend.OpenGraph(); err != nil {
			log.Fatal(err)
		}
	}
	svc := newGraphService(gs, newPrefsFile(appID), bench)

	opts := application.Options{
		Name:        appTitle,
		Description: "GGUIX node graph editor",
		Services:    []application.Service{application.NewService(svc)},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: assetMiddleware(),
		},
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	}
	configureTarget(&opts)
	app := application.New(opts)
	setupTarget(app, svc)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
