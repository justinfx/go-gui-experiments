package main

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"

	"gguix/core/graph"
)

// palette is graph.Colors parsed into NSGo colors.
type palette struct {
	canvas, grid, body, border, text, selected, kindText core.Color
	link, port, kind                                    map[string]core.Color
	status                                              map[graph.Status]core.Color
}

func parseHex(s string) core.Color {
	c, err := core.ParseColor(s)
	if err != nil {
		return core.RGB(0xff00ff)
	}
	return c
}

func parsePalette(p graph.Palette) palette {
	conv := func(m map[string]string) map[string]core.Color {
		out := map[string]core.Color{}
		for k, v := range m {
			out[k] = parseHex(v)
		}
		return out
	}
	st := map[graph.Status]core.Color{}
	for k, v := range p.Status {
		st[k] = parseHex(v)
	}
	return palette{
		canvas: parseHex(p.Canvas), grid: parseHex(p.Grid), body: parseHex(p.NodeBody), border: parseHex(p.NodeBorder),
		text: parseHex(p.NodeText), selected: parseHex(p.Selected), kindText: parseHex(p.KindText),
		link: conv(p.Link), port: conv(p.Port), kind: conv(p.Kind), status: st,
	}
}

var palettes = [2]palette{parsePalette(graph.Colors(false)), parsePalette(graph.Colors(true))}

func paletteFor(dark bool) palette {
	if dark {
		return palettes[1]
	}
	return palettes[0]
}

const (
	nodeRadius = 6.0
	gridStep   = 24.0
	statusDot  = 8.0
)

var (
	titleFont = core.Font{Size: 12, Weight: core.FontWeightMedium}
	portFont  = core.Font{Size: 11}
)

func f32(v float64) float32 { return float32(v) }

// circle adds a full circle subpath to the current path.
func circle(d *core.Drawing, x, y, r float64) {
	d.MoveTo(f32(x+r), f32(y))
	d.Arc(f32(x), f32(y), f32(r), 0, 2*math.Pi, false)
}

// batch splits a long run of same-color shapes into paths of batchSize
// subpaths. CoreGraphics' move_to_point slows down as a context path
// grows, so one path of thousands of shapes costs far more on the main
// thread than a few dozen paths of a few hundred.
const batchSize = 200

type batch struct {
	d            *core.Drawing
	n            int
	fill, stroke bool
}

func newBatch(d *core.Drawing, fill, stroke bool) *batch {
	d.BeginPath()
	return &batch{d: d, fill: fill, stroke: stroke}
}

func (b *batch) flush() {
	if b.fill {
		b.d.Fill()
	}
	if b.stroke {
		b.d.Stroke()
	}
	b.d.BeginPath()
	b.n = 0
}

// tick counts one shape and flushes a full batch.
func (b *batch) tick() {
	b.n++
	if b.n >= batchSize {
		b.flush()
	}
}

// end draws what is left.
func (b *batch) end() {
	if b.n > 0 {
		b.flush()
	}
}

// drawGraph records the whole visible graph. It culls nodes and links
// outside the viewport and simplifies by zoom (detailLevel).
func (a *app) drawGraph(d *core.Drawing, size core.Size, dark bool) {
	pal := paletteFor(dark)
	w, h := float64(size.Width), float64(size.Height)
	d.SetFillColor(pal.canvas).FillRect(0, 0, f32(w), f32(h))
	vp := a.vp
	vp.W, vp.H = w, h
	z := vp.Zoom
	if z <= 0 || len(a.g.Nodes) == 0 {
		a.drew(0)
		return
	}
	level := detailLevel(z)
	d.Save()
	d.Scale(f32(z), f32(z))
	d.Translate(f32(-vp.OX), f32(-vp.OY))
	vx0, vy0, vx1, vy1 := vp.visible()

	// Grid: dots every gridStep units, hidden below 30%.
	if z >= 0.30 {
		d.SetFillColor(pal.grid)
		b := newBatch(d, true, false)
		r := 1.0 / z
		for x := math.Floor(vx0/gridStep) * gridStep; x <= vx1; x += gridStep {
			for y := math.Floor(vy0/gridStep) * gridStep; y <= vy1; y += gridStep {
				d.Rect(f32(x-r), f32(y-r), f32(2*r), f32(2*r))
				b.tick()
			}
		}
		b.end()
	}

	// Links, batched by type; the selected node's links come after, on top.
	lw := math.Max(2, 1/z)
	d.SetLineWidth(f32(lw))
	byType := map[string][]int{}
	var selLinks []int
	for i, e := range a.g.Edges {
		if a.sel != 0 && (e.From == a.sel || e.To == a.sel) {
			selLinks = append(selLinks, i)
			continue
		}
		byType[e.Type] = append(byType[e.Type], i)
	}
	strokeLinks := func(list []int) {
		b := newBatch(d, false, true)
		for _, i := range list {
			e := a.g.Edges[i]
			fi, ok1 := a.idx[e.From]
			ti, ok2 := a.idx[e.To]
			if !ok1 || !ok2 {
				continue
			}
			x1, y1 := a.g.Nodes[fi].OutputPos(e.FromPort)
			x2, y2 := a.g.Nodes[ti].InputPos(e.ToPort)
			bx0, by0, bx1, by1 := linkBounds(x1, y1, x2, y2)
			if !vp.rectVisible(bx0, by0, bx1, by1) {
				continue
			}
			c1x, c1y, c2x, c2y := linkControls(x1, y1, x2, y2)
			d.MoveTo(f32(x1), f32(y1))
			d.CubicTo(f32(c1x), f32(c1y), f32(c2x), f32(c2y), f32(x2), f32(y2))
			b.tick()
		}
		b.end()
	}
	for _, t := range []string{"image", "mask", "number"} {
		if list := byType[t]; len(list) > 0 {
			d.SetStrokeColor(pal.link[t])
			strokeLinks(list)
			delete(byType, t)
		}
	}
	for t, list := range byType { // any type the palette does not name
		d.SetStrokeColor(pal.link[t])
		strokeLinks(list)
	}
	if len(selLinks) > 0 {
		d.SetStrokeColor(pal.selected)
		strokeLinks(selLinks)
	}

	// Visible nodes.
	vis := make([]int, 0, 256)
	for i, n := range a.g.Nodes {
		if vp.nodeVisible(n) {
			vis = append(vis, i)
		}
	}
	H := graph.NodeHeaderH

	// Bodies and borders.
	d.SetFillColor(pal.body)
	if level > 0 {
		d.SetStrokeColor(pal.border).SetLineWidth(f32(1 / math.Max(z, 1)))
	}
	bb := newBatch(d, true, level > 0)
	// Below 20% a corner radius is about a pixel and the 1-unit border a
	// tenth of one: plain rectangles and no border look the same there and
	// skip CoreGraphics' rounded-rect path appends (the profile's hot spot).
	for _, i := range vis {
		n := a.g.Nodes[i]
		if level == 0 {
			d.Rect(f32(n.X), f32(n.Y), f32(n.Width()), f32(n.Height()))
		} else {
			d.RoundRect(f32(n.X), f32(n.Y), f32(n.Width()), f32(n.Height()), nodeRadius)
		}
		bb.tick()
	}
	bb.end()

	// Title bars, batched by kind.
	kinds := map[string][]int{}
	for _, i := range vis {
		k := a.g.Nodes[i].Kind
		kinds[k] = append(kinds[k], i)
	}
	for k, list := range kinds {
		d.SetFillColor(pal.kind[k])
		b := newBatch(d, true, false)
		for _, i := range list {
			n := a.g.Nodes[i]
			if level == 0 {
				d.Rect(f32(n.X), f32(n.Y), f32(n.Width()), f32(H))
			} else {
				d.RoundRectCorners(f32(n.X), f32(n.Y), f32(n.Width()), f32(H), nodeRadius, nodeRadius, 0, 0)
			}
			b.tick()
		}
		b.end()
	}

	if level >= 1 {
		// Status dots.
		byStatus := map[graph.Status][]int{}
		for _, i := range vis {
			s := a.g.Nodes[i].Status
			byStatus[s] = append(byStatus[s], i)
		}
		for s, list := range byStatus {
			d.SetFillColor(pal.status[s])
			b := newBatch(d, true, false)
			for _, i := range list {
				n := a.g.Nodes[i]
				circle(d, n.X+n.Width()-8-statusDot/2, n.Y+H/2, statusDot/2)
				b.tick()
			}
			b.end()
		}
		// Ports, batched by type.
		ports := map[string][][2]float64{}
		for _, i := range vis {
			n := a.g.Nodes[i]
			for p, pt := range n.Inputs {
				x, y := n.InputPos(p)
				ports[pt.Type] = append(ports[pt.Type], [2]float64{x, y})
			}
			for p, pt := range n.Outputs {
				x, y := n.OutputPos(p)
				ports[pt.Type] = append(ports[pt.Type], [2]float64{x, y})
			}
		}
		for t, list := range ports {
			d.SetFillColor(pal.port[t])
			b := newBatch(d, true, false)
			for _, p := range list {
				circle(d, p[0], p[1], graph.PortRadius)
				b.tick()
			}
			b.end()
		}
		// Titles.
		d.SetTextBaseline(core.BaselineMiddle).SetTextAlign(core.TextAlignStart).SetFillColor(pal.kindText)
		for _, i := range vis {
			n := a.g.Nodes[i]
			d.FillText(n.Title, f32(n.X+10), f32(n.Y+H/2), titleFont)
		}
	}
	if level >= 2 {
		d.SetFillColor(pal.text)
		for _, i := range vis {
			n := a.g.Nodes[i]
			d.SetTextAlign(core.TextAlignStart)
			for p, pt := range n.Inputs {
				x, y := n.InputPos(p)
				d.FillText(pt.Name, f32(x+graph.PortRadius+6), f32(y), portFont)
			}
			d.SetTextAlign(core.TextAlignEnd)
			for p, pt := range n.Outputs {
				x, y := n.OutputPos(p)
				d.FillText(pt.Name, f32(x-graph.PortRadius-6), f32(y), portFont)
			}
		}
	}

	// Selection outline.
	if i, ok := a.idx[a.sel]; ok && a.sel != 0 {
		n := a.g.Nodes[i]
		d.SetStrokeColor(pal.selected).SetLineWidth(f32(math.Max(2, 1.5/z)))
		d.BeginPath()
		d.RoundRect(f32(n.X-1), f32(n.Y-1), f32(n.Width()+2), f32(n.Height()+2), nodeRadius+1)
		d.Stroke()
	}
	d.Restore()
	a.drew(len(vis))
}

// pointer state for a press on the canvas.
type dragState struct {
	active bool
	node   int // node index under the press, -1 for empty canvas
	sx, sy float64
	lx, ly float64
	moved  bool
}

// canvasView is the graph canvas with its pointer, wheel and pinch handling.
func canvasView(cx *core.Scope, a *app) core.Node {
	var drag dragState
	var pinchStart float64
	focus := &core.Ref{}

	endDrag := func() { drag.active = false }
	return core.View{
		TestID: "graph-canvas",
		Ref:    focus,
		Style:  core.Style{FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0), MinHeight: core.Pt(0), Overflow: core.Hidden},
		OnLayout: func(b core.Bounds) {
			a.setCanvasSize(float64(b.Size.Width), float64(b.Size.Height))
		},
		OnPressDown: func(e core.PressEvent) {
			x, y := float64(e.Position.X), float64(e.Position.Y)
			gx, gy := a.vp.toGraph(x, y)
			drag = dragState{active: true, node: hitNode(a.g.Nodes, gx, gy), sx: x, sy: y, lx: x, ly: y}
		},
		OnMouseMove: func(e core.MouseEvent) {
			if !drag.active {
				return
			}
			if e.PressedButton != core.MouseButtonLeft {
				endDrag()
				return
			}
			x, y := float64(e.Position.X), float64(e.Position.Y)
			if !drag.moved && math.Hypot(x-drag.sx, y-drag.sy) < 3 {
				return
			}
			drag.moved = true
			dx, dy := x-drag.lx, y-drag.ly
			drag.lx, drag.ly = x, y
			if drag.node >= 0 {
				a.moveNode(drag.node, dx/a.vp.Zoom, dy/a.vp.Zoom)
			} else {
				a.pan(dx, dy)
			}
		},
		OnPressUp: func(core.PressEvent) {
			if drag.active && !drag.moved {
				id := int64(0)
				if drag.node >= 0 {
					id = a.g.Nodes[drag.node].ID
				}
				a.requestSelect(id)
			}
			endDrag()
		},
		OnWheel: func(e core.WheelEvent) {
			mod := e.Modifiers.Platform || e.Modifiers.Control
			if mod {
				f := math.Exp(-float64(e.Delta.Y) * 0.005)
				a.zoomAbout(a.vp.Zoom*f, float64(e.Position.X), float64(e.Position.Y))
				return
			}
			a.pan(-float64(e.Delta.X), -float64(e.Delta.Y))
		},
		OnPinch: func(e core.GestureEvent) {
			if e.Phase == core.GestureBegan {
				pinchStart = a.vp.Zoom
			}
			if pinchStart <= 0 {
				pinchStart = a.vp.Zoom
			}
			a.zoomAbout(pinchStart*float64(e.Value), float64(e.Position.X), float64(e.Position.Y))
			if e.Phase == core.GestureEnded {
				pinchStart = 0
			}
		},
		Children: []core.Node{core.Canvas{
			TestID: "graph",
			Label:  "Node graph",
			Style:  core.Style{FlexGrow: 1},
			Draw: func(d *core.Drawing, size core.Size) {
				a.rView.Watch()
				a.rGraph.Watch()
				a.rSel.Watch()
				a.drawGraph(d, size, cx.Env().Dark())
			},
		}},
	}
}
