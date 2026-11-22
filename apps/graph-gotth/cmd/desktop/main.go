// Command desktop runs the GGUIX Graph GoTTH server in this process on a
// random loopback port and shows it in a webview_go window.
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	webview "github.com/webview/webview_go"

	graphgotth "gguix/apps/graph-gotth"
	"gguix/core/backend"
	"gguix/core/graph"
)

var processStart = time.Now()

func init() { runtime.LockOSThread() }

func main() {
	disableAppNap()
	bench := os.Getenv("GGUIX_BENCH") == "1"
	var svc graph.Service
	if bench {
		svc = graph.NewMemory(graph.Options{Latency: 50 * time.Millisecond, Seed: graph.DefaultOptions().Seed})
	} else {
		var err error
		if svc, err = backend.OpenGraph(); err != nil {
			log.Fatal(err)
		}
	}
	_, store, err := backend.Open(graphgotth.AppID)
	if err != nil {
		log.Fatal(err)
	}
	w := webview.New(false)
	defer w.Destroy()
	srv := graphgotth.New(graphgotth.Options{
		Svc:     svc,
		Prefs:   store,
		Desktop: true,
		Bench:   bench,
		StartMs: processStart.UnixMilli(),
		Quit:    func() { w.Dispatch(func() { w.Terminate() }) },
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go func() { _ = http.Serve(ln, srv.Handler()) }()
	if bench {
		srv.BenchWatchdog(120 * time.Second)
	}

	p := srv.Prefs()
	w.SetTitle("GGUIX Graph - GoTTH")
	w.SetSize(p.WindowWidth, p.WindowHeight, webview.HintNone)
	w.SetSize(1024, 640, webview.HintMin)
	url := fmt.Sprintf("http://%s/", ln.Addr())
	if id := os.Getenv("GGUIX_SELECT"); id != "" {
		url += "?select=" + id // screenshot hook: select a node after launch
	}
	// GGUIX_SHOT_VIEW=center:<id>:<zoom> selects a node and centers it at the zoom.
	if v := strings.Split(os.Getenv("GGUIX_SHOT_VIEW"), ":"); len(v) == 3 && v[0] == "center" {
		url += "?select=" + v[1] + "&zoom=" + v[2]
	}
	w.Navigate(url)
	w.Run()
	_ = srv.Flush()
}
