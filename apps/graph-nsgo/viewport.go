package main

import (
	"math"

	"gguix/core/graph"
)

// Zoom limits and the Fit margin (section 4.2).
const (
	minZoom   = 0.02
	maxZoom   = 4.00
	fitMargin = 40.0
)

// viewport maps graph units to canvas points: screen = (g - origin) * zoom.
// OX, OY is the graph point at the canvas's top-left corner.
type viewport struct {
	OX, OY float64
	Zoom   float64
	W, H   float64 // canvas size in points
}

func clampZoom(z float64) float64 { return math.Min(maxZoom, math.Max(minZoom, z)) }

func (v viewport) toScreen(gx, gy float64) (float64, float64) {
	return (gx - v.OX) * v.Zoom, (gy - v.OY) * v.Zoom
}

func (v viewport) toGraph(sx, sy float64) (float64, float64) {
	return sx/v.Zoom + v.OX, sy/v.Zoom + v.OY
}

// zoomAbout sets the zoom to z keeping the graph point under screen point
// (sx, sy) where it is.
func (v *viewport) zoomAbout(z, sx, sy float64) {
	gx, gy := v.toGraph(sx, sy)
	v.Zoom = clampZoom(z)
	v.OX = gx - sx/v.Zoom
	v.OY = gy - sy/v.Zoom
}

// panScreen moves the content by (dx, dy) screen points.
func (v *viewport) panScreen(dx, dy float64) {
	v.OX -= dx / v.Zoom
	v.OY -= dy / v.Zoom
}

// centerOn puts graph point (gx, gy) in the middle of the canvas.
func (v *viewport) centerOn(gx, gy float64) {
	v.OX = gx - v.W/2/v.Zoom
	v.OY = gy - v.H/2/v.Zoom
}

// fit shows the rectangle with fitMargin points around it.
func (v *viewport) fit(minX, minY, maxX, maxY float64) {
	w, h := maxX-minX, maxY-minY
	if w <= 0 || h <= 0 || v.W <= 2*fitMargin || v.H <= 2*fitMargin {
		return
	}
	z := math.Min((v.W-2*fitMargin)/w, (v.H-2*fitMargin)/h)
	v.Zoom = clampZoom(z)
	v.centerOn((minX+maxX)/2, (minY+maxY)/2)
}

// visible returns the graph-unit rectangle the canvas shows.
func (v viewport) visible() (x0, y0, x1, y1 float64) {
	return v.OX, v.OY, v.OX + v.W/v.Zoom, v.OY + v.H/v.Zoom
}

// rectVisible reports whether a graph rectangle touches the visible area.
func (v viewport) rectVisible(x0, y0, x1, y1 float64) bool {
	vx0, vy0, vx1, vy1 := v.visible()
	return x1 >= vx0 && x0 <= vx1 && y1 >= vy0 && y0 <= vy1
}

// nodeVisible culls a node by its box (plus the port circles that stick
// out of its sides).
func (v viewport) nodeVisible(n graph.Node) bool {
	r := graph.PortRadius
	return v.rectVisible(n.X-r, n.Y, n.X+n.Width()+r, n.Y+n.Height())
}

// linkControls returns the cubic bezier's control points for a link from
// output (x1, y1) to input (x2, y2), per graph.CurveOffset.
func linkControls(x1, y1, x2, y2 float64) (c1x, c1y, c2x, c2y float64) {
	off := graph.CurveOffset(x1, x2)
	return x1 + off, y1, x2 - off, y2
}

// linkBounds is a box that holds the whole curve (the hull of its four
// points).
func linkBounds(x1, y1, x2, y2 float64) (bx0, by0, bx1, by1 float64) {
	c1x, _, c2x, _ := linkControls(x1, y1, x2, y2)
	bx0 = math.Min(math.Min(x1, x2), math.Min(c1x, c2x))
	bx1 = math.Max(math.Max(x1, x2), math.Max(c1x, c2x))
	by0, by1 = math.Min(y1, y2), math.Max(y1, y2)
	return
}

// hitNode returns the index of the topmost node under graph point (gx, gy),
// -1 for none. Later nodes are drawn on top, so they are tested first.
func hitNode(nodes []graph.Node, gx, gy float64) int {
	for i := len(nodes) - 1; i >= 0; i-- {
		n := nodes[i]
		if gx >= n.X && gx <= n.X+n.Width() && gy >= n.Y && gy <= n.Y+n.Height() {
			return i
		}
	}
	return -1
}

// detailLevel is how much a node draws at a zoom: 2 everything, 1 no port
// names (below 40%), 0 boxes and title bars only, no text (below 20%).
func detailLevel(zoom float64) int {
	switch {
	case zoom < 0.20:
		return 0
	case zoom < 0.40:
		return 1
	}
	return 2
}
