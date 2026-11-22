//go:build js

package main

import "syscall/js"

// The web probe is setInterval drift: a 16 ms interval on the page's main
// thread, recording how late each tick fires.
func startProbe(a *app) *probe {
	p := &probe{stop: make(chan struct{})}
	perf := js.Global().Get("performance")
	last := perf.Call("now").Float()
	cb := js.FuncOf(func(js.Value, []js.Value) any {
		now := perf.Call("now").Float()
		if d := now - last - 16; d > 0 {
			p.record(d)
		} else {
			p.record(0)
		}
		last = now
		return nil
	})
	id := js.Global().Call("setInterval", cb, 16)
	go func() {
		<-p.stop
		js.Global().Call("clearInterval", id)
		cb.Release()
	}()
	return p
}
