//go:build !darwin && !js

package main

import "time"

// Elsewhere the probe posts to NSGo's engine goroutine.
func startProbe(a *app) *probe {
	p := &probe{stop: make(chan struct{})}
	go func() {
		t := time.NewTicker(16 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-p.stop:
				return
			case <-t.C:
				at := time.Now()
				a.post(func() { p.record(float64(time.Since(at).Microseconds()) / 1000) })
			}
		}
	}()
	return p
}
