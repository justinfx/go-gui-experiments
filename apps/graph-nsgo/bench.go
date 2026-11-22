package main

import (
	"math"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	gx "gguix/core"
	"gguix/core/graph"
)

// startBench runs the bench script (section 5) once the first frame is up.
func startBench(cx *core.Scope, a *app) {
	cx.RequestAnimationFrame(func(time.Time) { go runBench(a) })
}

// onUI runs f on the engine goroutine and waits until f calls done.
func onUI(a *app, f func(done func())) {
	ch := make(chan struct{}, 1)
	a.post(func() { f(func() { ch <- struct{}{} }) })
	select {
	case <-ch:
	case <-time.After(60 * time.Second):
		gx.EmitMetric("error", map[string]any{"msg": "step timed out"})
	}
}

// probe is the UI tick probe: every 16 ms it posts a no-op and records how
// late it ran.
type probe struct {
	mu   sync.Mutex
	gaps []float64
	stop chan struct{}
}

func (p *probe) record(g float64) {
	p.mu.Lock()
	p.gaps = append(p.gaps, g)
	p.mu.Unlock()
}

func (p *probe) finish() (maxGap, p95 float64) {
	close(p.stop)
	time.Sleep(20 * time.Millisecond)
	p.mu.Lock()
	defer p.mu.Unlock()
	g := append([]float64(nil), p.gaps...)
	if len(g) == 0 {
		return 0, 0
	}
	sort.Float64s(g)
	return round1(g[len(g)-1]), round1(g[int(math.Ceil(0.95*float64(len(g))))-1])
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func msSince(t time.Time) float64 { return round1(float64(time.Since(t).Microseconds()) / 1000) }

func runBench(a *app) {
	// 1. ready
	onUI(a, func(done func()) {
		a.loadGraph(graph.SizeLarge, func() { a.afterFrame(done) })
	})
	gx.EmitMetric("ready", map[string]any{"ms": round1(float64(gx.SinceStart().Microseconds()) / 1000)})

	// 2. center
	t0 := time.Now()
	onUI(a, func(done func()) {
		left := 2
		one := func() {
			left--
			if left == 0 {
				done()
			}
		}
		a.selectNode(102500, one)
		a.centerNode(102500, 1)
		a.afterFrame(one)
	})
	gx.EmitMetric("center", map[string]any{"ms": msSince(t0)})

	// 3. pan
	p := startProbe(a)
	t0 = time.Now()
	for k := 0; k < 200; k++ {
		a.post(func() {
			a.vp.OX += 40
			a.vp.OY += 15
			a.viewChanged()
		})
		time.Sleep(16 * time.Millisecond)
	}
	onUI(a, func(done func()) { a.afterFrame(done) })
	total := msSince(t0)
	mx, p95 := p.finish()
	gx.EmitMetric("pan", map[string]any{"total_ms": total, "max_gap_ms": mx, "p95_gap_ms": p95})

	// 4. zoom_out: untimed recenter on the graph's middle at 100%, then
	// 60 geometric steps from 100% to 5%.
	onUI(a, func(done func()) {
		a.vp.Zoom = 1
		a.vp.centerOn((a.g.MinX+a.g.MaxX)/2, (a.g.MinY+a.g.MaxY)/2)
		a.viewChanged()
		a.afterFrame(done)
	})
	p = startProbe(a)
	t0 = time.Now()
	ratio := math.Pow(0.05, 1.0/60)
	for k := 1; k <= 60; k++ {
		z := math.Pow(ratio, float64(k))
		a.post(func() { a.zoomAbout(z, a.vp.W/2, a.vp.H/2) })
		time.Sleep(16 * time.Millisecond)
	}
	onUI(a, func(done func()) { a.afterFrame(done) })
	total = msSince(t0)
	mx, p95 = p.finish()
	var vis int
	onUI(a, func(done func()) { vis = a.drawnNodes; done() })
	gx.EmitMetric("zoom_out", map[string]any{"total_ms": total, "max_gap_ms": mx, "p95_gap_ms": p95, "visible_nodes": vis})

	// 5. select
	var times []float64
	for id := int64(100100); id <= 102000; id += 100 {
		t := time.Now()
		onUI(a, func(done func()) { a.selectNode(id, done) })
		times = append(times, msSince(t))
	}
	sort.Float64s(times)
	gx.EmitMetric("select", map[string]any{"median_ms": round1((times[9] + times[10]) / 2), "max_ms": times[len(times)-1]})

	// 6. save
	t0 = time.Now()
	onUI(a, func(done func()) {
		a.editForm(func(f *fields) { f.title = "Bench edit" })
		a.save(done)
	})
	gx.EmitMetric("save", map[string]any{"ms": msSince(t0)})

	gx.EmitMetric("done", map[string]any{})
	a.post(func() {
		if a.quit != nil {
			a.quit()
		}
	})
}

// benchLatency forces the bench's 50 ms latency.
func benchLatency() {
	if gx.BenchEnabled() {
		os.Setenv("GGUIX_LATENCY_MS", "50")
	}
}
