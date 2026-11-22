package main

import (
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"gguix/core"
)

// onUI runs f on the UI thread and waits for it.
func onUI(f func()) {
	done := make(chan struct{})
	mygo.RunOnMain(func() { f(); close(done) })
	<-done
}

// waitDrawn waits until a paint has finished for view generation gen or later.
func waitDrawn(a *app, gen uint64) {
	for a.painted.Load() < gen {
		time.Sleep(time.Millisecond)
	}
}

func waitFor(cond func() bool) {
	for !cond() {
		time.Sleep(time.Millisecond)
	}
}

// probe schedules a no-op on the UI thread every 16 ms and records how
// long it waited to run.
type probe struct {
	mu   sync.Mutex
	gaps []float64
	stop chan struct{}
	done chan struct{}
}

func startProbeNative() *probe {
	p := &probe{stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(p.done)
		t := time.NewTicker(16 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-p.stop:
				return
			case <-t.C:
				t0 := time.Now()
				mygo.RunOnMain(func() {
					d := core.Ms(time.Since(t0))
					p.mu.Lock()
					p.gaps = append(p.gaps, d)
					p.mu.Unlock()
				})
			}
		}
	}()
	return p
}

func (p *probe) finish() (maxMs, p95Ms float64) {
	close(p.stop)
	<-p.done
	time.Sleep(20 * time.Millisecond)
	p.mu.Lock()
	g := slices.Clone(p.gaps)
	p.mu.Unlock()
	if len(g) == 0 {
		return 0, 0
	}
	slices.Sort(g)
	r := func(x float64) float64 { return float64(int(x*10+0.5)) / 10 }
	return r(g[len(g)-1]), r(g[min(len(g)-1, int(float64(len(g))*0.95))])
}

// runBench runs the section 5 steps.
func runBench(a *app, quit func()) {
	// 1. ready
	var gen uint64
	waitFor(func() bool {
		ok := false
		onUI(func() { ok = a.graphLoaded && !a.needFit; gen = a.viewGen.Load() })
		return ok
	})
	waitDrawn(a, gen)
	core.EmitMetric("ready", map[string]any{"ms": core.Ms(core.SinceStart())})

	// 2. center
	t0 := time.Now()
	onUI(func() {
		a.selectNode(102500)
		a.centerOn(102500, 1)
		gen = a.viewGen.Load()
	})
	waitFor(func() bool { return a.detailShown.Load() == 102500 })
	onUI(func() { gen = max(gen, a.viewGen.Load()) })
	waitDrawn(a, gen)
	core.EmitMetric("center", map[string]any{"ms": core.Ms(time.Since(t0))})

	// 3. pan
	pr := startProbe()
	t0 = time.Now()
	tk := time.NewTicker(16 * time.Millisecond)
	for i := 0; i < 200; i++ {
		<-tk.C
		mygo.RunOnMain(func() {
			a.vp.TX -= 40 * a.vp.Zoom
			a.vp.TY -= 15 * a.vp.Zoom
			a.changed()
		})
	}
	tk.Stop()
	onUI(func() { gen = a.viewGen.Load() })
	waitDrawn(a, gen)
	total := time.Since(t0)
	mx, p95 := pr.finish()
	core.EmitMetric("pan", map[string]any{"total_ms": core.Ms(total), "max_gap_ms": mx, "p95_gap_ms": p95})

	// 4. zoom_out
	onUI(func() {
		a.vp.centerOn((a.g.MinX+a.g.MaxX)/2, (a.g.MinY+a.g.MaxY)/2, 1, a.cw, a.ch)
		gen = a.changed()
	})
	waitDrawn(a, gen)
	pr = startProbe()
	t0 = time.Now()
	tk = time.NewTicker(16 * time.Millisecond)
	for i := 1; i <= 60; i++ {
		<-tk.C
		z := 1.0 * pow(0.05, float64(i)/60)
		mygo.RunOnMain(func() {
			a.vp.zoomAbout(a.cw/2, a.ch/2, z)
			a.changed()
		})
	}
	tk.Stop()
	onUI(func() { gen = a.viewGen.Load() })
	waitDrawn(a, gen)
	total = time.Since(t0)
	mx, p95 = pr.finish()
	core.EmitMetric("zoom_out", map[string]any{"total_ms": core.Ms(total), "max_gap_ms": mx, "p95_gap_ms": p95,
		"visible_nodes": a.visibleDrawn.Load()})

	// 5. select
	var ds []float64
	for id := int64(100100); id <= 102000; id += 100 {
		t0 = time.Now()
		onUI(func() { a.selectNode(id) })
		waitFor(func() bool { return a.detailShown.Load() == id })
		onUI(func() { gen = a.viewGen.Load() })
		waitDrawn(a, gen)
		ds = append(ds, core.Ms(time.Since(t0)))
	}
	sorted := slices.Clone(ds)
	slices.Sort(sorted)
	med := (sorted[len(sorted)/2-1] + sorted[len(sorted)/2]) / 2
	core.EmitMetric("select", map[string]any{"median_ms": med, "max_ms": sorted[len(sorted)-1]})

	// 6. save
	t0 = time.Now()
	var id int64
	onUI(func() {
		id = a.selID
		a.f.cur.title = "Bench edit"
		a.save()
	})
	waitFor(func() bool {
		ok := false
		onUI(func() { ok = !a.saving && a.g.Nodes[a.idx[id]].Title == "Bench edit"; gen = a.viewGen.Load() })
		return ok
	})
	waitDrawn(a, gen)
	core.EmitMetric("save", map[string]any{"ms": core.Ms(time.Since(t0))})

	core.EmitMetric("done", map[string]any{})
	quit()
}
