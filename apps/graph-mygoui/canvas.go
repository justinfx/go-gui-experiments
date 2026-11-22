package main

import (
	"math"

	"github.com/egoist/mygo/ui"

	"gguix/core/graph"
)

// Level-of-detail thresholds.
const (
	lodPortNames = 0.4 // below: no port names
	lodTitleOnly = 0.2 // below: title bars only, no text, no ports
	lodGrid      = 0.3 // below: no grid
	gridStep     = 40.0
	dragSlop     = 3
)

// palette is graph.Colors converted once per theme.
type palette struct {
	dark                                              bool
	canvas, grid, body, border, text, selected, kText ui.Color
	link, port, kind                                  map[string]ui.Color
	status                                            map[graph.Status]ui.Color
}

var palCache [2]*palette

func colorsFor(dark bool) *palette {
	k := 0
	if dark {
		k = 1
	}
	if palCache[k] != nil {
		return palCache[k]
	}
	gp := graph.Colors(dark)
	conv := func(m map[string]string) map[string]ui.Color {
		out := map[string]ui.Color{}
		for k, v := range m {
			out[k] = ui.Hex(v)
		}
		return out
	}
	p := &palette{dark: dark,
		canvas: ui.Hex(gp.Canvas), grid: ui.Hex(gp.Grid), body: ui.Hex(gp.NodeBody), border: ui.Hex(gp.NodeBorder),
		text: ui.Hex(gp.NodeText), selected: ui.Hex(gp.Selected), kText: ui.Hex(gp.KindText),
		link: conv(gp.Link), port: conv(gp.Port), kind: conv(gp.Kind), status: map[graph.Status]ui.Color{}}
	for s, v := range gp.Status {
		p.status[s] = ui.Hex(v)
	}
	palCache[k] = p
	return p
}

// canvasView is the graph canvas element: Draw paints it, HandleInput
// takes the pointer, wheel and pinch.
func (a *app) canvasView(c *ui.Context) {
	ui.Box(c.Key("canvas")).Grow(1).Fill().Clip().Label("Graph canvas").
		Draw(a.paint).
		HandleInput(a.canvasInput)
}

var (
	scratchIdx  []int
	scratchPts  [][2]float32
	scratchSelE []int
)

func (a *app) paint(p *ui.Painter, r ui.Rect) {
	gen := a.viewGen.Load()
	a.cw, a.ch = float64(r.W), float64(r.H)
	if a.needFit && a.graphLoaded && r.W > 0 {
		go a.post(func() {}) // the view fits, now that the canvas size is known
	}
	pal := colorsFor(a.dark)
	p.Fill(r, pal.canvas, 0)
	p.Clip(r, 0, func() {
		a.paintGrid(p, r, pal)
		if a.graphLoaded {
			a.paintGraph(p, r, pal)
		}
	})
	a.painted.Store(gen)
}

func (a *app) paintGrid(p *ui.Painter, r ui.Rect, pal *palette) {
	z := a.vp.Zoom
	if z < lodGrid {
		return
	}
	vis := a.vp.visibleRect(a.cw, a.ch)
	step := gridStep
	dot := float32(math.Max(1, 1.5*z))
	for gx := math.Floor(vis.X0/step) * step; gx <= vis.X1; gx += step {
		for gy := math.Floor(vis.Y0/step) * step; gy <= vis.Y1; gy += step {
			sx, sy := a.vp.toScreen(gx, gy)
			p.Fill(ui.Rect{X: r.X + float32(sx) - dot/2, Y: r.Y + float32(sy) - dot/2, W: dot, H: dot}, pal.grid, dot/2)
		}
	}
}

func (a *app) paintGraph(p *ui.Painter, r ui.Rect, pal *palette) {
	z := a.vp.Zoom
	ox, oy := float64(r.X), float64(r.Y)
	vis := a.vp.visibleRect(a.cw, a.ch)
	nodes := a.g.Nodes

	// Links, culled by the control polygon's box; the selected node's
	// links are drawn after, on top.
	lw := float32(2)
	selE := scratchSelE[:0]
	for i := range a.g.Edges {
		e := &a.g.Edges[i]
		fi, ok1 := a.idx[e.From]
		ti, ok2 := a.idx[e.To]
		if !ok1 || !ok2 {
			continue
		}
		if fi == a.selIdx || ti == a.selIdx {
			selE = append(selE, i)
			continue
		}
		b := linkCurve(&nodes[fi], &nodes[ti], e.FromPort, e.ToPort)
		if !b.bounds().intersects(vis) {
			continue
		}
		scratchPts = b.flatten(a.vp, ox, oy, scratchPts[:0])
		p.StrokePolyline(scratchPts, lw, pal.link[e.Type])
	}
	scratchSelE = selE

	// Nodes.
	idx := visibleNodes(nodes, vis, scratchIdx[:0])
	scratchIdx = idx
	a.visibleDrawn.Store(int64(len(idx)))
	for _, i := range idx {
		if i == a.selIdx {
			continue
		}
		a.paintNode(p, ox, oy, &nodes[i], pal, false)
	}
	for _, i := range selE {
		e := &a.g.Edges[i]
		b := linkCurve(&nodes[a.idx[e.From]], &nodes[a.idx[e.To]], e.FromPort, e.ToPort)
		if !b.bounds().intersects(vis) {
			continue
		}
		scratchPts = b.flatten(a.vp, ox, oy, scratchPts[:0])
		p.StrokePolyline(scratchPts, lw, pal.selected)
	}
	if a.selIdx >= 0 && a.selIdx < len(nodes) && nodeRect(&nodes[a.selIdx]).intersects(vis) {
		a.paintNode(p, ox, oy, &nodes[a.selIdx], pal, true)
	}
	_ = z
}

func (a *app) paintNode(p *ui.Painter, ox, oy float64, n *graph.Node, pal *palette, selected bool) {
	z := a.vp.Zoom
	zf := float32(z)
	sx, sy := a.vp.toScreen(n.X, n.Y)
	box := ui.Rect{X: float32(sx + ox), Y: float32(sy + oy), W: float32(n.Width() * z), H: float32(n.Height() * z)}
	rad := 6 * zf
	hh := float32(graph.NodeHeaderH * z)
	kind := pal.kind[n.Kind]

	if z < lodTitleOnly {
		// Title bar color only, the body as a plain box.
		p.Fill(box, pal.body, rad)
		p.Fill(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: hh}, kind, rad)
		if selected {
			p.Stroke(box, pal.selected, rad, 2)
		}
		return
	}

	p.Fill(box, pal.body, rad)
	p.FillRadii(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: hh}, [4]float32{rad, rad, 0, 0}, kind)
	p.Stroke(box, pal.border, rad, 1)
	// Status dot, 8 px, at the right end of the title bar.
	dot := 8 * zf
	p.Fill(ui.Rect{X: box.X + box.W - 10*zf - dot, Y: box.Y + (hh-dot)/2, W: dot, H: dot}, pal.status[n.Status], dot/2)
	fs := 12 * zf
	p.Clip(ui.Rect{X: box.X, Y: box.Y, W: box.W - 22*zf, H: hh}, 0, func() {
		p.Text(box.X+8*zf, box.Y+(hh-fs*1.25)/2, n.Title, fs, pal.kText)
	})

	pr := float32(graph.PortRadius * z)
	names := z >= lodPortNames
	pfs := 11 * zf
	for i, pt := range n.Inputs {
		x, y := n.InputPos(i)
		cx, cy := a.vp.toScreen(x, y)
		cx, cy = cx+ox, cy+oy
		p.Fill(ui.Rect{X: float32(cx) - pr, Y: float32(cy) - pr, W: 2 * pr, H: 2 * pr}, pal.port[pt.Type], pr)
		if names {
			p.Text(float32(cx)+pr+4*zf, float32(cy)-pfs*0.65, pt.Name, pfs, pal.text)
		}
	}
	for i, pt := range n.Outputs {
		x, y := n.OutputPos(i)
		cx, cy := a.vp.toScreen(x, y)
		cx, cy = cx+ox, cy+oy
		p.Fill(ui.Rect{X: float32(cx) - pr, Y: float32(cy) - pr, W: 2 * pr, H: 2 * pr}, pal.port[pt.Type], pr)
		if names {
			w, _ := p.MeasureText(0, ui.Span{Text: pt.Name, Size: pfs})
			p.Text(float32(cx)-pr-4*zf-w, float32(cy)-pfs*0.65, pt.Name, pfs, pal.text)
		}
	}
	if selected {
		p.Stroke(box, pal.selected, rad, 2)
	}
}

// canvasInput: press on a node drags it, elsewhere pans; a press without
// a move selects or clears; scroll pans, Cmd/Ctrl+wheel and pinch zoom.
func (a *app) canvasInput(ev ui.InputEvent) bool {
	pr := &a.press
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 || !a.graphLoaded {
			return false
		}
		gx, gy := a.vp.toGraph(float64(ev.X), float64(ev.Y))
		pr.on, pr.moved = true, false
		pr.node = hitNode(a.g.Nodes, a.selIdx, gx, gy)
		pr.x0, pr.y0, pr.lastX, pr.lastY = ev.X, ev.Y, ev.X, ev.Y
		return true
	case ui.InputPointerMove:
		if !pr.on {
			return false
		}
		if !pr.moved && math.Hypot(float64(ev.X-pr.x0), float64(ev.Y-pr.y0)) < dragSlop {
			return true
		}
		pr.moved = true
		dx, dy := float64(ev.X-pr.lastX), float64(ev.Y-pr.lastY)
		pr.lastX, pr.lastY = ev.X, ev.Y
		if pr.node >= 0 {
			n := &a.g.Nodes[pr.node]
			n.X += dx / a.vp.Zoom
			n.Y += dy / a.vp.Zoom
		} else {
			a.vp.TX += dx
			a.vp.TY += dy
		}
		a.changed()
		return true
	case ui.InputPointerUp:
		if !pr.on {
			return false
		}
		pr.on = false
		if !pr.moved && !ev.Canceled {
			if pr.node >= 0 {
				a.requestSelect(a.g.Nodes[pr.node].ID)
			} else {
				a.requestSelect(0)
			}
		}
		return true
	case ui.InputScroll:
		if ev.Mods&(ui.Super|ui.Ctrl) != 0 {
			f := math.Exp(-float64(ev.DY) * 0.01)
			if !ev.Precise {
				f = 1.25
				if ev.DY > 0 {
					f = 0.8
				}
			}
			a.vp.zoomAbout(float64(ev.X), float64(ev.Y), a.vp.Zoom*f)
		} else {
			a.vp.TX -= float64(ev.DX)
			a.vp.TY -= float64(ev.DY)
		}
		a.changed()
		return true
	case ui.InputZoom:
		a.vp.zoomAbout(float64(ev.X), float64(ev.Y), a.vp.Zoom*float64(ev.Scale))
		a.changed()
		return true
	}
	return false
}
