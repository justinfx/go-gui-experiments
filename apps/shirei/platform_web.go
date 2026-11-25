//go:build js

package main

import (
	"bytes"
	"context"
	"syscall/js"

	"gguix/core"
	"gguix/core/bench"
	"gguix/core/host"

	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/app"
)

const isWeb = true
const canImport = false // no file access from the browser sandbox here (gap)
const hostActionsNote = "Not available in the browser"

// host.Current blocks on GET /api/host with the remote tag, so it is fetched
// from a goroutine and posted to the UI thread.
func initialHost() host.Info {
	return host.Info{Source: host.SourceUnavailable, Notes: []string{"loading…"}}
}

func runAsync(f func()) { go f() }

func run(a *App) {
	go func() {
		hi := host.Current(appID)
		Post(func() { a.host = hi })
	}()
	app.SetupWindow(appTitle, 0, 0)
	if a.bench {
		d := &benchDriver{a: a}
		a.benchStart = func() { go bench.Run(context.Background(), a.svc, d) }
	}
	app.Run(a.frame)
}

func (a *App) quit()             {}
func (a *App) recordWindowSize() {}
func (a *App) reveal(string)     {}

func (a *App) beginExport() {
	if a.exporting {
		return
	}
	a.startExport("gguix-export.csv", nil)
}

// runExport builds the CSV in memory and hands it to the browser as a
// download (web-remote streams it from the server through the remote client).
func runExport(ctx context.Context, svc core.DataService, q core.Query, path string, progress func(int, int)) (int, error) {
	var buf bytes.Buffer
	n, err := svc.Export(ctx, q, &buf, progress)
	if err != nil || path == "" {
		return n, err
	}
	download(path, buf.Bytes())
	return n, nil
}

func download(name string, data []byte) {
	u8 := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(u8, data)
	blob := js.Global().Get("Blob").New([]any{u8}, map[string]any{"type": "text/csv"})
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	doc := js.Global().Get("document")
	el := doc.Call("createElement", "a")
	el.Set("href", url)
	el.Set("download", name)
	doc.Get("body").Call("appendChild", el)
	el.Call("click")
	el.Call("remove")
	js.Global().Get("URL").Call("revokeObjectURL", url)
}

func (a *App) platformDialogs() {}
