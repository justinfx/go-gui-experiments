//go:build !js

package main

import (
	"log"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"

	gx "gguix/core"
	corebackend "gguix/core/backend"
)

func main() {
	benchLatency()
	svc, err := corebackend.OpenGraph()
	if err != nil {
		log.Fatal(err)
	}
	_, store, err := corebackend.Open(appID)
	if err != nil {
		log.Fatal(err)
	}
	a := newApp(svc, store, gx.BenchEnabled())
	ww, wh := a.prefs.WindowWidth, a.prefs.WindowHeight
	if a.bench || ww < 1024 {
		ww = 1280
	}
	if a.bench || wh < 640 {
		wh = 800
	}
	nsgo.Run(rootView(a),
		nsgo.WindowSize(core.Points(ww), core.Points(wh)),
		nsgo.WindowConstraints(core.WindowConstraints{MinWidth: 1024, MinHeight: 640}),
	)
	a.flushPrefs()
}
