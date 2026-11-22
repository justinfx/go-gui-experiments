//go:build js

package main

import (
	"syscall/js"
)

// startProbe in the browser measures setInterval(16 ms) drift: how late
// each tick runs after the one before, beyond 16 ms.
func startProbe() *probe {
	p := &probe{stop: make(chan struct{}), done: make(chan struct{})}
	perf := js.Global().Get("performance")
	last := perf.Call("now").Float()
	cb := js.FuncOf(func(js.Value, []js.Value) any {
		now := perf.Call("now").Float()
		d := max(0, now-last-16)
		last = now
		p.mu.Lock()
		p.gaps = append(p.gaps, d)
		p.mu.Unlock()
		return nil
	})
	id := js.Global().Call("setInterval", cb, 16)
	go func() {
		<-p.stop
		js.Global().Call("clearInterval", id)
		cb.Release()
		close(p.done)
	}()
	return p
}
