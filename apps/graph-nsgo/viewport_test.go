package main

import (
	"context"
	"math"
	"testing"

	"gguix/core/graph"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestScreenGraphRoundTrip(t *testing.T) {
	v := viewport{OX: 100, OY: -50, Zoom: 0.5, W: 800, H: 600}
	gx, gy := v.toGraph(200, 100)
	if !near(gx, 500) || !near(gy, 150) {
		t.Fatalf("toGraph = %v,%v", gx, gy)
	}
	sx, sy := v.toScreen(gx, gy)
	if !near(sx, 200) || !near(sy, 100) {
		t.Fatalf("toScreen = %v,%v", sx, sy)
	}
}

func TestZoomAboutKeepsPoint(t *testing.T) {
	v := viewport{Zoom: 1, W: 800, H: 600}
	gx, gy := v.toGraph(300, 200)
	v.zoomAbout(2, 300, 200)
	nx, ny := v.toGraph(300, 200)
	if !near(gx, nx) || !near(gy, ny) || v.Zoom != 2 {
		t.Fatal("point under pointer moved")
	}
	v.zoomAbout(100, 0, 0)
	if v.Zoom != maxZoom {
		t.Fatal("zoom not clamped high")
	}
	v.zoomAbout(0.001, 0, 0)
	if v.Zoom != minZoom {
		t.Fatal("zoom not clamped low")
	}
}

func TestFitMargin(t *testing.T) {
	v := viewport{W: 1080, H: 680}
	v.fit(0, 0, 1000, 100)
	if !near(v.Zoom, 1) {
		t.Fatalf("zoom %v", v.Zoom)
	}
	sx, _ := v.toScreen(0, 0)
	if !near(sx, fitMargin) {
		t.Fatalf("left margin %v", sx)
	}
}

func TestCullAndHit(t *testing.T) {
	n := graph.Node{X: 1000, Y: 1000, Inputs: []graph.Port{{Name: "in", Type: "image"}}}
	v := viewport{Zoom: 1, W: 500, H: 500}
	if v.nodeVisible(n) {
		t.Fatal("far node visible")
	}
	v.centerOn(1050, 1020)
	if !v.nodeVisible(n) {
		t.Fatal("centered node culled")
	}
	nodes := []graph.Node{n, {X: 1010, Y: 1010}}
	if got := hitNode(nodes, 1015, 1015); got != 1 {
		t.Fatalf("hit %d, want topmost 1", got)
	}
	if got := hitNode(nodes, 0, 0); got != -1 {
		t.Fatalf("hit %d on empty", got)
	}
}

func TestLinkControls(t *testing.T) {
	off := graph.CurveOffset(0, 300)
	c1x, c1y, c2x, c2y := linkControls(0, 10, 300, 50)
	if !near(c1x, off) || c1y != 10 || !near(c2x, 300-off) || c2y != 50 {
		t.Fatal("control points")
	}
	x0, _, x1, _ := linkBounds(0, 10, 300, 50)
	if x0 > math.Min(0, 300-off) || x1 < math.Max(300, off) {
		t.Fatal("bounds do not hold controls")
	}
}

func TestDetailLevel(t *testing.T) {
	if detailLevel(1) != 2 || detailLevel(0.3) != 1 || detailLevel(0.1) != 0 {
		t.Fatal("levels")
	}
}

func TestFormMapping(t *testing.T) {
	m := graph.NewMemory(graph.Options{Seed: 1})
	g, _ := m.Graph(context.Background(), graph.SizeSmall)
	d, err := m.Detail(context.Background(), g.Nodes[3].ID)
	if err != nil {
		t.Fatal(err)
	}
	var f form
	f.load(d)
	if f.dirty() {
		t.Fatal("dirty after load")
	}
	f.cur.title = "x"
	if !f.dirty() {
		t.Fatal("not dirty")
	}
	e := f.edit()
	if e.Title != "x" || len(e.Params) != len(d.Params) {
		t.Fatal("edit mapping")
	}
	f.cur.title = ""
	if err := graph.Validate(d, f.edit()); err == nil {
		t.Fatal("empty title should fail")
	}
}
