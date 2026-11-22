//go:build darwin && !js

package main

import (
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

// The desktop tick probe schedules its no-op on the macOS main thread, where
// NSGo replays drawings, with libdispatch's dispatch_async_f on the main
// queue (through purego, which NSGo already uses).
var (
	mainOnce  sync.Once
	mainQueue uintptr
	asyncF    func(q, ctx, fn uintptr)
	mainCB    uintptr
	mainMu    sync.Mutex
	mainJobs  = map[uintptr]func(){}
	mainNext  uintptr
)

func initMain() {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	q, err := purego.Dlsym(lib, "_dispatch_main_q")
	if err != nil {
		return
	}
	mainQueue = q
	purego.RegisterLibFunc(&asyncF, lib, "dispatch_async_f")
	mainCB = purego.NewCallback(func(ctx uintptr) {
		mainMu.Lock()
		f := mainJobs[ctx]
		delete(mainJobs, ctx)
		mainMu.Unlock()
		if f != nil {
			f()
		}
	})
}

// onMainThread runs f on the main thread; false if dispatch is unavailable.
func onMainThread(f func()) bool {
	mainOnce.Do(initMain)
	if mainQueue == 0 {
		return false
	}
	mainMu.Lock()
	mainNext++
	id := mainNext
	mainJobs[id] = f
	mainMu.Unlock()
	asyncF(mainQueue, id, mainCB)
	return true
}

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
				if !onMainThread(func() { p.record(float64(time.Since(at).Microseconds()) / 1000) }) {
					a.post(func() { p.record(float64(time.Since(at).Microseconds()) / 1000) })
				}
			}
		}
	}()
	return p
}
