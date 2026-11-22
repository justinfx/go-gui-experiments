package main

import (
	"math"

	"gguix/core/graph"
)

// Zoom limits.
const (
	minZoom   = 0.02
	maxZoom   = 4.0
	fitMargin = 40.0
)

// viewport maps graph units to canvas pixels: screen = graph*Zoom + T,
// with screen relative to the canvas box's top-left corner.
type viewport struct {
	Zoom   float64
	TX, TY float64
}

func clampZoom(z float64) float64 { return math.Max(minZoom, math.Min(maxZoom, z)) }

func (v viewport) toScreen(gx, gy float64) (float64, float64) {
	return gx*v.Zoom + v.TX, gy*v.Zoom + v.TY
}

func (v viewport) toGraph(sx, sy float64) (float64, float64) {
	return (sx - v.TX) / v.Zoom, (sy - v.TY) / v.Zoom
}

// zoomAbout sets the zoom to z (clamped), keeping the graph point under
// (sx, sy) where it is on screen.
func (v *viewport) zoomAbout(sx, sy, z float64) {
	gx, gy := v.toGraph(sx, sy)
	v.Zoom = clampZoom(z)
	v.TX = sx - gx*v.Zoom
	v.TY = sy - gy*v.Zoom
}

// fit shows the rectangle (graph units) in a w x h canvas with the margin.
func (v *viewport) fit(minX, minY, maxX, maxY, w, h float64) {
	bw, bh := math.Max(maxX-minX, 1), math.Max(maxY-minY, 1)
	z := math.Min((w-2*fitMargin)/bw, (h-2*fitMargin)/bh)
	v.Zoom = clampZoom(z)
	cx, cy := (minX+maxX)/2, (minY+maxY)/2
	v.TX = w/2 - cx*v.Zoom
	v.TY = h/2 - cy*v.Zoom
}

// centerOn puts graph point (gx, gy) in the middle of a w x h canvas at zoom z.
func (v *viewport) centerOn(gx, gy, z, w, h float64) {
	v.Zoom = clampZoom(z)
	v.TX = w/2 - gx*v.Zoom
	v.TY = h/2 - gy*v.Zoom
}

// visibleRect is the graph-unit rectangle a w x h canvas shows.
func (v viewport) visibleRect(w, h float64) rect {
	x0, y0 := v.toGraph(0, 0)
	x1, y1 := v.toGraph(w, h)
	return rect{x0, y0, x1, y1}
}

type rect struct{ X0, Y0, X1, Y1 float64 }

func (r rect) intersects(o rect) bool {
	return r.X0 <= o.X1 && o.X0 <= r.X1 && r.Y0 <= o.Y1 && o.Y0 <= r.Y1
}

func (r rect) contains(x, y float64) bool {
	return x >= r.X0 && x <= r.X1 && y >= r.Y0 && y <= r.Y1
}

func nodeRect(n *graph.Node) rect {
	return rect{n.X, n.Y, n.X + n.Width(), n.Y + n.Height()}
}

// bezier is one link's cubic: P0 the output port, P3 the input port, and
// the control points offset horizontally by graph.CurveOffset.
type bezier struct{ X0, Y0, X1, Y1, X2, Y2, X3, Y3 float64 }

func linkCurve(from, to *graph.Node, fromPort, toPort int) bezier {
	x0, y0 := from.OutputPos(fromPort)
	x3, y3 := to.InputPos(toPort)
	off := graph.CurveOffset(x0, x3)
	return bezier{x0, y0, x0 + off, y0, x3 - off, y3, x3, y3}
}

// bounds is the control polygon's box, which contains the curve.
func (b bezier) bounds() rect {
	return rect{
		math.Min(math.Min(b.X0, b.X1), math.Min(b.X2, b.X3)),
		math.Min(math.Min(b.Y0, b.Y1), math.Min(b.Y2, b.Y3)),
		math.Max(math.Max(b.X0, b.X1), math.Max(b.X2, b.X3)),
		math.Max(math.Max(b.Y0, b.Y1), math.Max(b.Y2, b.Y3)),
	}
}

func (b bezier) at(t float64) (float64, float64) {
	u := 1 - t
	a, bb, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
	return a*b.X0 + bb*b.X1 + c*b.X2 + d*b.X3, a*b.Y0 + bb*b.Y1 + c*b.Y2 + d*b.Y3
}

// segments picks how many straight pieces flatten the curve for a control
// polygon of screen length l: about one per 10 px, 2 to 32.
func segments(l float64) int {
	n := int(l / 10)
	return max(2, min(32, n))
}

// flatten appends the curve, mapped by v, as a polyline in screen
// coordinates offset by (ox, oy).
func (b bezier) flatten(v viewport, ox, oy float64, dst [][2]float32) [][2]float32 {
	l := (math.Hypot(b.X1-b.X0, b.Y1-b.Y0) + math.Hypot(b.X2-b.X1, b.Y2-b.Y1) + math.Hypot(b.X3-b.X2, b.Y3-b.Y2)) * v.Zoom
	n := segments(l)
	for i := 0; i <= n; i++ {
		x, y := b.at(float64(i) / float64(n))
		sx, sy := v.toScreen(x, y)
		dst = append(dst, [2]float32{float32(sx + ox), float32(sy + oy)})
	}
	return dst
}

// hitNode returns the index of the topmost node under graph point (gx,
// gy), checking top first (drawn last), or -1.
func hitNode(nodes []graph.Node, top int, gx, gy float64) int {
	if top >= 0 && top < len(nodes) && nodeRect(&nodes[top]).contains(gx, gy) {
		return top
	}
	for i := len(nodes) - 1; i >= 0; i-- {
		if nodeRect(&nodes[i]).contains(gx, gy) {
			return i
		}
	}
	return -1
}

// visibleNodes appends the indexes of the nodes that intersect vis.
func visibleNodes(nodes []graph.Node, vis rect, dst []int) []int {
	for i := range nodes {
		if nodeRect(&nodes[i]).intersects(vis) {
			dst = append(dst, i)
		}
	}
	return dst
}

func pow(x, y float64) float64 { return math.Pow(x, y) }
