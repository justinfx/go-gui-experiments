//go:build js

package main

import (
	"log"

	"github.com/nsgo-dev/nsgo"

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
	nsgo.Run(rootView(newApp(svc, store, gx.BenchEnabled())))
}
