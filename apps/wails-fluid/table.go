package main

import (
	"math"

	"gguix/core"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	tableRowH   = 22.0 // VirtualList's own default row height
	headerH     = 28.0
	cellPad     = 8.0
	minColWidth = 40.0
	bodySize    = 13.0
)

// paintTableRow draws row i of the table. It only reads: the pager never blocks.
func (a *App) paintTableRow(r *fluidui.Renderer, i int, b fluidui.Rect, s fluidui.VirtualRowState) {
	t := &r.Theme
	switch {
	case i == a.selRow:
		r.Fill(b, 0, t.Accent)
	case s.Hovered:
		r.Fill(b, 0, t.Muted)
	}
	it, ok := a.pager.Row(i)
	if ok && !a.painted.Load() {
		a.painted.Store(true)
	}
	cy := b.Y + b.H/2
	view := a.tableView()
	x := b.X
	for ci := range a.cols {
		c := &a.cols[ci]
		left, right := x+cellPad, x+c.width-cellPad
		x += c.width
		if x < view.X || left > view.X+view.W {
			continue // scrolled out sideways
		}
		if !ok {
			drawFitted(r, fluidui.Rect{X: left, Y: b.Y, W: right - left, H: b.H}, "…", bodySize, 400, t.MutedForeground)
			continue
		}
		switch c.kind {
		case cellStock:
			drawStockBar(r, left, cy, stockBarFor(it.Quantity, t.Dark))
			tx := left + stockBarW + 6
			drawFitted(r, fluidui.Rect{X: tx, Y: b.Y, W: x - tx, H: b.H}, c.text(it), bodySize, 400, t.Foreground)
		case cellStatus:
			drawBadge(r, left, cy, 11, statusBadgeFor(it.Status, t.Dark))
		case cellStars:
			drawStars(r, left, cy, bodySize, starsFor(it.Rating, t.Dark), t.Foreground)
		default:
			text := c.text(it)
			box := fluidui.Rect{X: left, Y: b.Y, W: right - left, H: b.H}
			if c.right || c.center {
				if w := textWidth(r, text, bodySize, 400); w < box.W {
					shift := box.W - w
					if c.center {
						shift /= 2
					}
					box.X, box.W = box.X+shift, w
				}
			}
			drawFitted(r, box, text, bodySize, 400, t.Foreground)
		}
	}
}

// tableHeader is the fixed header row: a custom element, because no stock widget
// pairs a header with a VirtualList. It follows the list's horizontal offset.
type tableHeader struct {
	app      *App
	hover    int
	dragging int // column being resized, or -1
	dragX    float64
	dragW    float64
	pressed  int
}

func newTableHeader(a *App) *tableHeader {
	return &tableHeader{app: a, hover: -1, dragging: -1, pressed: -1}
}

func (h *tableHeader) Measure(c fluidui.ElementConstraints) fluidui.ElementSize {
	return fluidui.ElementSize{Width: 200, Height: headerH}
}
func (h *tableHeader) Layout(fluidui.ElementSize) {}

func (h *tableHeader) Paint(r *fluidui.Renderer, c fluidui.CustomPaintContext) {
	a, t, b := h.app, &r.Theme, c.Bounds
	r.Fill(b, 0, t.Muted)
	x := b.X - a.tableScrollX()
	for i := range a.cols {
		col := &a.cols[i]
		box := fluidui.Rect{X: x + cellPad, Y: b.Y, W: col.width - 2*cellPad, H: b.H}
		if i == h.hover && h.dragging < 0 {
			r.Fill(fluidui.Rect{X: x, Y: b.Y, W: col.width, H: b.H}, 0, t.Accent)
		}
		label := headerLabel(*col, a.query)
		if w := textWidth(r, label, 12, 600); w < box.W && (col.right || col.center) {
			shift := box.W - w
			if col.center {
				shift /= 2
			}
			box.X, box.W = box.X+shift, w
		}
		drawFitted(r, box, label, 12, 600, t.Foreground)
		x += col.width
		r.Fill(fluidui.Rect{X: x - 1, Y: b.Y + 6, W: 1, H: b.H - 12}, 0, t.Border)
	}
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, t.Border)
}

// at finds the column under x, and the column whose right edge is within reach.
func (h *tableHeader) at(x float64) (col, edge int) {
	col, edge = -1, -1
	left := -h.app.tableScrollX()
	for i := range h.app.cols {
		right := left + h.app.cols[i].width
		if math.Abs(x-right) <= 4 {
			edge = i
		}
		if x >= left && x < right {
			col = i
		}
		left = right
	}
	return
}

func (h *tableHeader) HandleEvent(ctx fluidui.CustomElementContext, e fluidui.CustomElementEvent) bool {
	switch e.Kind {
	case fluidui.CustomPointerLeave:
		h.hover = -1
		h.setCursor(false)
	case fluidui.CustomWheel:
		_ = h.app.ui.ScrollTo(tableID, h.app.tableScrollX()+e.DeltaX, h.app.scrollY(tableID))
		return e.DeltaX != 0
	case fluidui.CustomPointer:
		p := e.Pointer
		col, edge := h.at(p.X)
		switch p.Phase {
		case fluidui.PointerPress:
			if edge >= 0 {
				h.dragging, h.dragX, h.dragW = edge, p.X, h.app.cols[edge].width
				return true
			}
			h.pressed = col
		case fluidui.PointerMove:
			if h.dragging >= 0 {
				h.app.resizeColumn(h.dragging, h.dragW+p.X-h.dragX)
				return true
			}
			h.hover = col
			h.setCursor(edge >= 0)
		case fluidui.PointerRelease:
			if h.dragging < 0 && h.pressed >= 0 && h.pressed == col {
				h.app.clickHeader(col)
			}
			h.dragging, h.pressed = -1, -1
		case fluidui.PointerCancel:
			h.dragging, h.pressed = -1, -1
		}
	}
	ctx.Invalidate()
	return true
}

func (h *tableHeader) setCursor(resize bool) {
	w, ok := h.app.ui.Lookup(headerID)
	if !ok {
		return
	}
	w.CursorOverride = nil
	if resize {
		c := fluidui.CursorEWResize
		w.CursorOverride = &c
	}
}

func (a *App) resizeColumn(i int, width float64) {
	a.cols[i].width = max(minColWidth, width)
	a.applyTableWidth()
}

// applyTableWidth tells the list how wide its rows are. VirtualList lays its rows
// out at the viewport's width, so the overflow is declared on its public Root.
func (a *App) applyTableWidth() {
	if a.table != nil {
		a.table.Root().ContentWidth = columnsWidth(a.cols) + 10
	}
}

// clickHeader sorts by a column, or reverses it when it is already the sort.
func (a *App) clickHeader(i int) {
	f := a.cols[i].sort
	by := a.query.SortBy
	if by == "" {
		by = core.SortID
	}
	a.setSort(f, f == by && !a.query.Desc)
}
