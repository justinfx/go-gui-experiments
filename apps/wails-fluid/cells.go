package main

import (
	"image/color"
	"math"
	"sync"

	"gguix/core"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// inks is the section 4.5.1 palette converted once per theme, so painting a row
// parses no hex strings.
type inks struct {
	badgeBG, badgeFG     [3]color.NRGBA
	track, fill, fillLow color.NRGBA
	starOn, starOff      color.NRGBA
	chipBG, chipFG       color.NRGBA
	tiles                [8]color.NRGBA
	tileText             color.NRGBA
}

func nrgba(hex string) color.NRGBA { return color.NRGBAModel.Convert(core.HexColor(hex)).(color.NRGBA) }

func newInks(dark bool) *inks {
	p := core.Colors(dark)
	k := &inks{
		track: nrgba(p.StockTrack), fill: nrgba(p.StockFill), fillLow: nrgba(p.StockFillLow),
		starOn: nrgba(p.StarFilled), starOff: nrgba(p.StarEmpty),
		chipBG: nrgba(p.Featured.Background), chipFG: nrgba(p.Featured.Text), tileText: nrgba(p.TileText),
	}
	for _, s := range core.AllStatuses {
		b := p.Badge(s)
		k.badgeBG[s], k.badgeFG[s] = nrgba(b.Background), nrgba(b.Text)
	}
	for _, c := range core.AllCategories {
		k.tiles[c] = nrgba(p.Tile(c))
	}
	return k
}

var lightInks, darkInks = newInks(false), newInks(true)

func inksFor(dark bool) *inks {
	if dark {
		return darkInks
	}
	return lightInks
}

// The three values below are all a custom cell draws. The painters take them and
// nothing else, so a test that checks them checks what reaches the screen.
type stockBar struct {
	fraction    float64
	track, fill color.NRGBA
}

type badge struct {
	text   string
	bg, fg color.NRGBA
}

type starRow struct {
	full, half, empty int
	on, off           color.NRGBA
	text              string
}

func stockBarFor(qty int32, dark bool) stockBar {
	k := inksFor(dark)
	b := stockBar{fraction: core.StockFraction(qty), track: k.track, fill: k.fill}
	if core.StockLow(qty) {
		b.fill = k.fillLow
	}
	return b
}

func statusBadgeFor(s core.Status, dark bool) badge {
	k := inksFor(dark)
	return badge{text: s.String(), bg: k.badgeBG[s], fg: k.badgeFG[s]}
}

func featuredChip(dark bool) badge {
	k := inksFor(dark)
	return badge{text: "Featured", bg: k.chipBG, fg: k.chipFG}
}

func starsFor(rating float32, dark bool) starRow {
	k := inksFor(dark)
	f, h, e := core.Stars(rating)
	return starRow{full: f, half: h, empty: e, on: k.starOn, off: k.starOff, text: core.FormatRating(rating)}
}

const (
	stockBarW, stockBarH = 80.0, 8.0
	starSize, starGap    = 12.0, 1.0
)

// drawStockBar draws the 80x8 bar with its left edge at x, centered on cy.
func drawStockBar(r *fluidui.Renderer, x, cy float64, b stockBar) {
	box := fluidui.Rect{X: x, Y: cy - stockBarH/2, W: stockBarW, H: stockBarH}
	r.Fill(box, stockBarH/2, b.track)
	w := stockBarW * b.fraction
	if w <= 0 {
		return
	}
	if w >= stockBarH {
		box.W = w
		r.Fill(box, stockBarH/2, b.fill)
		return
	}
	// A fill narrower than its own rounded ends is a slice of the round end.
	r.Clip(fluidui.Rect{X: x, Y: box.Y, W: w, H: stockBarH}, 0, func() {
		r.Fill(fluidui.Rect{X: x, Y: box.Y, W: stockBarH, H: stockBarH}, stockBarH/2, b.fill)
	})
}

// drawBadge draws a pill with 8 px padding and returns its width.
func drawBadge(r *fluidui.Renderer, x, cy, size float64, b badge) float64 {
	const pad = 8.0
	tw := textWidth(r, b.text, size, 500)
	h := size*r.TextScale() + 6
	box := fluidui.Rect{X: x, Y: cy - h/2, W: tw + 2*pad, H: h}
	r.Fill(box, h/2, b.bg)
	r.Text(fluidui.Rect{X: x + pad, Y: box.Y, W: tw + 2, H: h}, b.text, size, 500, b.fg, false)
	return box.W
}

// starPoints is a unit star: ten points around (0,0), radius 1, first point up.
var starPoints = func() (pts [10][2]float64) {
	for i := range pts {
		radius := 1.0
		if i%2 == 1 {
			radius = 0.45
		}
		a := -math.Pi/2 + float64(i)*math.Pi/5
		pts[i] = [2]float64{radius * math.Cos(a), radius * math.Sin(a)}
	}
	return
}()

func drawStar(r *fluidui.Renderer, cx, cy float64, points [][2]float64, c color.NRGBA) {
	var buf [10][2]float64
	out := buf[:0]
	for _, p := range points {
		out = append(out, [2]float64{cx + p[0]*starSize/2, cy + p[1]*starSize/2})
	}
	r.Polygon(out, c)
}

// halfStar is the left half: the bottom inner point, around the left, to the top.
var halfStar = append(append([][2]float64{}, starPoints[5:]...), starPoints[0])

const starsWidth = 5*starSize + 4*starGap

// drawStars draws five 12 px stars from x, then the rating text, and returns the width.
func drawStars(r *fluidui.Renderer, x, cy, size float64, s starRow, ink color.NRGBA) float64 {
	for i := range 5 {
		cx := x + starSize/2 + float64(i)*(starSize+starGap)
		if i < s.full {
			drawStar(r, cx, cy, starPoints[:], s.on)
			continue
		}
		drawStar(r, cx, cy, starPoints[:], s.off)
		if i == s.full && s.half == 1 {
			drawStar(r, cx, cy, halfStar, s.on)
		}
	}
	tw := textWidth(r, s.text, size, 400)
	r.Text(fluidui.Rect{X: x + starsWidth + 4, Y: cy - 12, W: tw + 2, H: 24}, s.text, size, 400, ink, false)
	return starsWidth + 4 + tw
}

// textWidth caches measured widths: scrolling shows the same strings frame after
// frame, and right-aligned cells need the width every time.
type widthKey struct {
	text   string
	size   float64
	weight int
	scale  float64
}

var widths struct {
	sync.Mutex
	m map[widthKey]float64
}

func textWidth(r *fluidui.Renderer, s string, size float64, weight int) float64 {
	k := widthKey{s, size, weight, r.TextScale()}
	widths.Lock()
	defer widths.Unlock()
	if w, ok := widths.m[k]; ok {
		return w
	}
	w, _ := r.Measure(s, size, weight)
	if widths.m == nil || len(widths.m) > 20000 {
		widths.m = map[widthKey]float64{}
	}
	widths.m[k] = w
	return w
}

// drawFitted draws one line, ending in an ellipsis when it does not fit.
func drawFitted(r *fluidui.Renderer, b fluidui.Rect, s string, size float64, weight int, ink color.NRGBA) {
	if s == "" || b.W <= 0 {
		return
	}
	if textWidth(r, s, size, weight) > b.W {
		runes := []rune(s)
		lo, hi := 0, len(runes)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if textWidth(r, string(runes[:mid])+"…", size, weight) <= b.W {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		s = string(runes[:lo]) + "…"
	}
	b.W += 2 // the measured width is exact, and rounding must not wrap or clip the last glyph
	r.Text(b, s, size, weight, ink, false)
}

func drawRight(r *fluidui.Renderer, right, y, h float64, s string, size float64, weight int, ink color.NRGBA) float64 {
	w := textWidth(r, s, size, weight)
	r.Text(fluidui.Rect{X: right - w, Y: y, W: w + 2, H: h}, s, size, weight, ink, false)
	return w
}
