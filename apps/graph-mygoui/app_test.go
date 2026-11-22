package main

import (
	"context"
	"math"
	"sync"
	"testing"
	"time"

	"gguix/core/graph"
	"gguix/core/prefs"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestViewportRoundTrip(t *testing.T) {
	v := viewport{Zoom: 1.7, TX: 33, TY: -12}
	sx, sy := v.toScreen(100, 200)
	gx, gy := v.toGraph(sx, sy)
	if !near(gx, 100) || !near(gy, 200) {
		t.Fatal(gx, gy)
	}
}

func TestZoomAboutKeepsPoint(t *testing.T) {
	v := viewport{Zoom: 1, TX: 10, TY: 20}
	gx, gy := v.toGraph(300, 150)
	v.zoomAbout(300, 150, 2.5)
	sx, sy := v.toScreen(gx, gy)
	if !near(sx, 300) || !near(sy, 150) || v.Zoom != 2.5 {
		t.Fatal(sx, sy, v.Zoom)
	}
	v.zoomAbout(0, 0, 100)
	if v.Zoom != maxZoom {
		t.Fatal(v.Zoom)
	}
	v.zoomAbout(0, 0, 0.001)
	if v.Zoom != minZoom {
		t.Fatal(v.Zoom)
	}
}

func TestFit(t *testing.T) {
	var v viewport
	v.fit(0, 0, 1000, 500, 1080, 1000)
	if !near(v.Zoom, 1) {
		t.Fatal(v.Zoom)
	}
	x0, _ := v.toScreen(0, 0)
	x1, _ := v.toScreen(1000, 0)
	if !near(x0, 40) || !near(x1, 1040) {
		t.Fatal(x0, x1)
	}
}

func TestCullingAndHit(t *testing.T) {
	nodes := []graph.Node{{ID: 1, X: 0, Y: 0}, {ID: 2, X: 1000, Y: 1000}, {ID: 3, X: 50, Y: 10}}
	v := viewport{Zoom: 1}
	vis := v.visibleRect(500, 500)
	got := visibleNodes(nodes, vis, nil)
	if len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatal(got)
	}
	if hitNode(nodes, -1, 60, 20) != 2 { // overlap: later node is on top
		t.Fatal("top")
	}
	if hitNode(nodes, 0, 60, 20) != 0 { // the selected node is on top
		t.Fatal("selected")
	}
	if hitNode(nodes, -1, 600, 600) != -1 {
		t.Fatal("miss")
	}
}

func TestLinkCurve(t *testing.T) {
	a := graph.Node{X: 0, Y: 0, Outputs: []graph.Port{{Name: "out", Type: "image"}}}
	b := graph.Node{X: 400, Y: 100, Inputs: []graph.Port{{Name: "in", Type: "image"}}}
	c := linkCurve(&a, &b, 0, 0)
	x0, y0 := a.OutputPos(0)
	x3, y3 := b.InputPos(0)
	off := graph.CurveOffset(x0, x3)
	if c.X0 != x0 || c.Y0 != y0 || c.X3 != x3 || c.Y3 != y3 || c.X1 != x0+off || c.Y1 != y0 || c.X2 != x3-off || c.Y2 != y3 {
		t.Fatal(c)
	}
	pts := c.flatten(viewport{Zoom: 1}, 0, 0, nil)
	if len(pts) < 3 || pts[0][0] != float32(x0) || pts[len(pts)-1][1] != float32(y3) {
		t.Fatal(pts)
	}
	bb := c.bounds()
	for _, p := range pts {
		if !bb.contains(float64(p[0]), float64(p[1])) {
			t.Fatal("outside bounds", p)
		}
	}
}

func TestFindNode(t *testing.T) {
	nodes := []graph.Node{{ID: 1, Title: "Read plate"}, {ID: 2, Title: "Grade Key"}, {ID: 3, Title: "grade2"}}
	if id, ok := findNode(nodes, "  GRADE "); !ok || id != 2 {
		t.Fatal(id)
	}
	if _, ok := findNode(nodes, "zzz"); ok {
		t.Fatal("found")
	}
}

func TestFormDirtyAndEdit(t *testing.T) {
	svc := graph.NewMemory(graph.Options{})
	g, _ := svc.Graph(context.Background(), graph.SizeSmall)
	d, err := svc.Detail(context.Background(), g.Nodes[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	var f form
	f.load(d)
	if f.dirty() {
		t.Fatal("dirty on load")
	}
	f.cur.vals[0] = "changed"
	if !f.dirty() {
		t.Fatal("not dirty")
	}
	e := f.edit()
	if e.Params[d.Params[0].Name] != "changed" || len(e.Params) != len(d.Params) {
		t.Fatal(e)
	}
	f.revert()
	if f.dirty() {
		t.Fatal("dirty after revert")
	}
}

// The late Detail reply for node A must be dropped once B is selected.
func TestLateReplyIgnored(t *testing.T) {
	svc := graph.NewMemory(graph.Options{})
	a := newApp(svc, prefs.NewMemoryStore(), false)
	var mu sync.Mutex
	var queue []func()
	a.post = func(f func()) { mu.Lock(); queue = append(queue, f); mu.Unlock() }
	g, _ := svc.Graph(context.Background(), graph.SizeSmall)
	a.setGraph(g)
	idA, idB := g.Nodes[0].ID, g.Nodes[1].ID
	a.selectNode(idA)
	a.selectNode(idB)
	for {
		mu.Lock()
		n := len(queue)
		mu.Unlock()
		if n >= 2 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	for _, f := range queue {
		f()
	}
	if a.f.d.ID != idB || a.selID != idB {
		t.Fatal("showing", a.f.d.ID)
	}
}
